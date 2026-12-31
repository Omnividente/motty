package workbench

import "motty/internal/vault"

// Only the vault failure completion value is injected, not real vault damage.
func rev4641VaultFailure(s *State) {
	s.syncFailed(&partialRestoreError{cause: vault.ErrKeyLost, secrets: true})
}
