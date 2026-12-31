package services

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"

	"july/internal/db"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrIdentifierConflict = errors.New("identifier belongs to another user")
	ErrMultipleUsers      = errors.New("emails match multiple existing users")
)

type IdentifierType string

const (
	IdentifierEmail  IdentifierType = "email"
	IdentifierGitHub IdentifierType = "github"
	IdentifierGitLab IdentifierType = "gitlab"
)

type txStarter interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type UserService struct {
	queries       *db.Queries
	pool          txStarter
	encryptionKey []byte // 32 bytes for AES-256, from env
}

func NewUserService(queries *db.Queries, pool txStarter, encryptionKey string) (*UserService, error) {
	key, err := hex.DecodeString(encryptionKey)
	if err != nil || len(key) != 32 {
		return nil, errors.New("ENCRYPTION_KEY must be a hex-encoded 32-byte key")
	}
	return &UserService{queries: queries, pool: pool, encryptionKey: key}, nil
}

func MustNewUserService(queries *db.Queries, pool txStarter, encKey string) *UserService {
	svc, err := NewUserService(queries, pool, encKey)
	if err != nil {
		log.Fatal().Err(err).Msg("invalid encryption key")
	}
	return svc
}

func (s *UserService) FindByID(ctx context.Context, id uuid.UUID) (db.User, error) {
	user, err := s.queries.GetUserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, ErrUserNotFound
	}
	return user, err
}

func (s *UserService) FindByUsername(ctx context.Context, username string) (db.User, error) {
	user, err := s.queries.GetUserByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, ErrUserNotFound
	}
	return user, err
}

// FindByKey looks up a user by identifier value (e.g., "github:12345")
func (s *UserService) FindByKey(ctx context.Context, key string) (db.User, error) {
	user, err := s.queries.FindUserByIdentifier(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, ErrUserNotFound
	}
	return user, err
}

// FindByIdentifier looks up a user by type and value
func (s *UserService) FindByIdentifier(ctx context.Context, idType IdentifierType, value string) (db.User, error) {
	key := fmt.Sprintf("%s:%s", idType, value)
	return s.FindByKey(ctx, key)
}

// FindByEmail looks up a user by email address
func (s *UserService) FindByEmail(ctx context.Context, email string) (db.User, error) {
	return s.FindByIdentifier(ctx, IdentifierEmail, email)
}

// UpsertIdentifier creates or updates an identifier for a user.
// Returns the identifier, whether it was created, and any error.
// Returns ErrIdentifierConflict if the identifier exists for a different user.
func (s *UserService) UpsertIdentifier(
	ctx context.Context,
	userID uuid.UUID,
	idType IdentifierType,
	value string,
	data map[string]any,
	verified bool,
	primary bool,
) (db.UserIdentifier, bool, error) {
	logger := log.Ctx(ctx)
	key := fmt.Sprintf("%s:%s", idType, value)
	logger.Info().Str("identifier", key).Msg("Upsert Identifier")

	existing, err := s.queries.GetUserIdentifier(ctx, key)
	if err == nil && existing.UserID != userID {
		return db.UserIdentifier{}, false, ErrIdentifierConflict
	}

	// Encrypt any token fields before persisting.
	// Emails and other non-token identifiers have empty data maps so this is a no-op for them.
	encrypted, err := s.encryptTokenData(data)
	if err != nil {
		return db.UserIdentifier{}, false, fmt.Errorf("encrypt identifier data: %w", err)
	}

	identifier, err := s.queries.UpsertUserIdentifier(ctx, db.UpsertUserIdentifierParams{
		Value:     key,
		Type:      string(idType),
		UserID:    userID,
		Verified:  verified,
		IsPrimary: primary,
		Data:      db.JSONB(encrypted),
	})
	if err != nil {
		return db.UserIdentifier{}, false, err
	}

	// Determine if created by comparing timestamps
	created := identifier.CreatedAt.Equal(identifier.UpdatedAt)
	return identifier, created, nil
}

// OAuthLoginOrRegister handles the OAuth login flow:
// 1. Find by OAuth provider ID -> login, update data
// 2. Find by verified email -> link account
// 3. Create new user
// Returns the user and whether a new user/identity was created.
func (s *UserService) OAuthLoginOrRegister(ctx context.Context, oauth OAuthUser) (db.User, bool, error) {
	logger := log.Ctx(ctx)
	idType := IdentifierType(oauth.Provider)
	verifiedEmails := filterVerifiedEmails(oauth.Emails)

	logger.Info().Str("idType", string(idType)).Msg("OAuth Login or Register")

	// 1. Check for existing OAuth identity
	if user, err := s.FindByKey(ctx, oauth.Key()); err == nil {
		// Update user info. The name syncs from the provider only until the
		// user saves a local name (name_overridden); after that the local
		// name is preserved.
		params := db.UpdateUserParams{
			ID:        user.ID,
			AvatarUrl: db.Text(coalesce(oauth.AvatarURL, db.StringFromNull(user.AvatarUrl))),
		}
		if !user.NameOverridden && oauth.Name != "" {
			params.Name = db.Text(oauth.Name)
		}
		err = s.queries.UpdateUser(ctx, params)
		if err != nil {
			return db.User{}, false, err
		}

		// Refresh user after update
		user, _ = s.queries.GetUserByID(ctx, user.ID)

		// Update OAuth identifier data
		if _, _, err := s.UpsertIdentifier(ctx, user.ID, idType, oauth.ID, oauth.Data, true, false); err != nil {
			return db.User{}, false, err
		}

		// Upsert any new emails
		emailsAdded, err := s.upsertEmails(ctx, user.ID, verifiedEmails)
		if err != nil {
			return db.User{}, false, err
		}

		return user, emailsAdded, nil
	}

	// 2. Check if any verified emails match existing users
	existingUser, err := s.findUserByEmails(ctx, verifiedEmails)
	if err != nil {
		return db.User{}, false, err
	}

	if existingUser != nil {
		// Link OAuth to existing user
		if _, _, err := s.UpsertIdentifier(ctx, existingUser.ID, idType, oauth.ID, oauth.Data, true, false); err != nil {
			return db.User{}, false, err
		}

		if _, err := s.upsertEmails(ctx, existingUser.ID, verifiedEmails); err != nil {
			return db.User{}, false, err
		}

		return *existingUser, false, nil
	}

	// 2b. Check if a webhook-created user has this username (Task 1 created users)
	// OAuth usernames are prefixed (gh-xxx, gl-xxx). Webhook users are also prefixed.
	if oauth.Username != "" {
		if user, err := s.queries.GetUserByUsername(ctx, oauth.Username); err == nil {
			// Link OAuth identity to this webhook-created user
			if _, _, err := s.UpsertIdentifier(ctx, user.ID, idType, oauth.ID, oauth.Data, true, false); err != nil {
				return db.User{}, false, err
			}

			// Update avatar from OAuth data. The name syncs from the provider
			// only until the user saves a local name (name_overridden).
			params := db.UpdateUserParams{
				ID:        user.ID,
				AvatarUrl: db.Text(coalesce(oauth.AvatarURL, db.StringFromNull(user.AvatarUrl))),
			}
			if !user.NameOverridden && oauth.Name != "" {
				params.Name = db.Text(oauth.Name)
			}
			if err := s.queries.UpdateUser(ctx, params); err != nil {
				return db.User{}, false, err
			}

			// Refresh user after update
			user, _ = s.queries.GetUserByID(ctx, user.ID)

			// Add verified emails from OAuth
			if _, err := s.upsertEmails(ctx, user.ID, verifiedEmails); err != nil {
				return db.User{}, false, err
			}

			logger.Info().Str("user_id", user.ID.String()).Str("username", oauth.Username).Msg("oauth linked to webhook-created user")
			return user, false, nil
		}
	}

	// 3. Create new user
	newUser, err := s.queries.CreateUser(ctx, db.CreateUserParams{
		ID:        db.NewID(),
		Username:  oauth.Username,
		Name:      oauth.Name,
		AvatarUrl: db.Text(oauth.AvatarURL),
		Role:      "user",
	})
	if err != nil {
		return db.User{}, false, err
	}

	// Add OAuth identifier
	if _, _, err := s.UpsertIdentifier(ctx, newUser.ID, idType, oauth.ID, oauth.Data, true, false); err != nil {
		return db.User{}, false, err
	}

	// Add email identifiers
	if _, err := s.upsertEmails(ctx, newUser.ID, verifiedEmails); err != nil {
		return db.User{}, false, err
	}

	return newUser, true, nil
}

// GetOAuthToken returns the stored access token for a given provider.
func (s *UserService) GetOAuthToken(ctx context.Context, userID uuid.UUID, provider IdentifierType) (string, error) {
	identifier, err := s.queries.GetUserIdentifierByUserAndType(ctx, db.GetUserIdentifierByUserAndTypeParams{
		UserID: userID,
		Type:   string(provider),
	})
	if err != nil {
		return "", err
	}
	data := db.FromJSONB(identifier.Data)
	token, _ := data["access_token"].(string)
	if token == "" {
		return "", fmt.Errorf("no access token found for %s", provider)
	}
	return decrypt(s.encryptionKey, token)
}

// encryptTokenData encrypts access_token and refresh_token fields in a data map.
// Returns a new map — never mutates the input.
func (s *UserService) encryptTokenData(data map[string]any) (map[string]any, error) {
	if len(data) == 0 {
		return data, nil
	}
	out := make(map[string]any, len(data))
	for k, v := range data {
		out[k] = v
	}
	for _, field := range []string{"access_token", "refresh_token"} {
		raw, ok := out[field].(string)
		if !ok || raw == "" {
			continue
		}
		// Already encrypted — don't double-encrypt.
		if !isPlaintextToken(raw) {
			continue
		}
		enc, err := Encrypt(s.encryptionKey, raw)
		if err != nil {
			return nil, fmt.Errorf("encrypt %s: %w", field, err)
		}
		out[field] = enc
	}
	return out, nil
}

// isPlaintextToken detects known plaintext token prefixes.
// GitHub tokens: "gho_", "ghp_", "ghs_"
// GitLab tokens are opaque but generally not valid base64 — we check for
// known GitHub prefixes only and treat everything else as encrypted.
func isPlaintextToken(s string) bool {
	return strings.HasPrefix(s, "gho_") ||
		strings.HasPrefix(s, "ghp_") ||
		strings.HasPrefix(s, "ghs_") ||
		strings.HasPrefix(s, "gloas-") // GitLab OAuth token prefix
}

func (s *UserService) findUserByEmails(ctx context.Context, emails []EmailAddress) (*db.User, error) {
	var found *db.User

	for _, email := range emails {
		user, err := s.FindByEmail(ctx, email.Email)
		if errors.Is(err, ErrUserNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}

		if found == nil {
			found = &user
		} else if found.ID != user.ID {
			return nil, ErrMultipleUsers
		}
	}

	return found, nil
}

func (s *UserService) upsertEmails(ctx context.Context, userID uuid.UUID, emails []EmailAddress) (bool, error) {
	anyCreated := false
	for _, email := range emails {
		_, created, err := s.UpsertIdentifier(
			ctx, userID, IdentifierEmail, email.Email,
			map[string]any{}, email.Verified, email.Primary,
		)
		if err != nil {
			return false, err
		}
		anyCreated = anyCreated || created
	}
	return anyCreated, nil
}

// GetVerifiedEmails returns all verified email addresses for a user
func (s *UserService) GetVerifiedEmails(ctx context.Context, userID uuid.UUID) ([]string, error) {
	identifiers, err := s.queries.GetVerifiedEmails(ctx, userID)
	if err != nil {
		return nil, err
	}

	emails := make([]string, 0, len(identifiers))
	for _, id := range identifiers {
		// Extract email from "email:foo@bar.com" format
		if len(id.Value) > 6 {
			emails = append(emails, id.Value[6:])
		}
	}
	return emails, nil
}

// Helpers

func filterVerifiedEmails(emails []EmailAddress) []EmailAddress {
	var verified []EmailAddress
	for _, e := range emails {
		if e.Verified {
			verified = append(verified, e)
		}
	}
	return verified
}

func coalesce(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// UpdateProfile updates the user's name and avatar URL
// Returns the updated user and any error
func (s *UserService) UpdateProfile(
	ctx context.Context,
	userID uuid.UUID,
	name string,
) (db.User, error) {
	logger := log.Ctx(ctx)
	// Update user record and mark the name as locally overridden so future
	// OAuth sign-ins will not replace it with the provider's name.
	err := s.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:             userID,
		Name:           db.Text(name),
		NameOverridden: db.Bool(true),
	})
	if err != nil {
		logger.Info().Msgf("Error updating profile %s", err)
		return db.User{}, err
	}

	// Return updated user
	return s.FindByID(ctx, userID)
}

// DeleteAccount soft-deletes a user account: it anonymizes the user row and
// removes all identifiers (OAuth identities, emails, tokens) in one
// transaction, so the account can never log in again.
func (s *UserService) DeleteAccount(ctx context.Context, userID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	q := s.queries.WithTx(tx)
	anonymizedUsername := "deleted-" + hex.EncodeToString(userID[:])[:12]

	if err := q.AnonymizeUser(ctx, db.AnonymizeUserParams{
		Username: anonymizedUsername,
		ID:       userID,
	}); err != nil {
		return fmt.Errorf("anonymize user: %w", err)
	}

	if err := q.DeleteUserIdentifiersByUser(ctx, userID); err != nil {
		return fmt.Errorf("delete user identifiers: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
