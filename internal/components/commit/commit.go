package commit

// ShortHash truncates a commit hash to its 7-character display form.
func ShortHash(hash string) string {
	if len(hash) >= 7 {
		return hash[:7]
	}
	return hash
}