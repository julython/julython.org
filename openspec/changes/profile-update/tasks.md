# Tasks

## 1. Verification

- [ ] 1.1 Run existing profile tests to verify the update flow works: `make test tests=./internal/features/profile/`
- [ ] 1.2 Verify the test output shows all profile update tests passing (authentication, validation, successful updates)
- [ ] 1.3 Review the UpdateSettings handler code to confirm it matches the spec requirements

## 2. Manual Testing (Optional)

- [ ] 2.1 Start the dev server with `make dev` and navigate to /profile/settings
- [ ] 2.2 Update the display name and verify it persists after page reload
- [ ] 2.3 Verify the updated name appears in the profile overview page
- [ ] 2.4 Test validation: submit empty name and name over 120 characters, verify error messages appear

## 3. Code Review

- [ ] 3.1 Review the UpdateProfile service method to confirm it updates the database correctly
- [ ] 3.2 Review the UpdateUser SQL query to confirm it updates the name column
- [ ] 3.3 Review the session update logic to confirm the updated name is stored correctly