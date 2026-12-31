package workbench

import "fmt"

// The old partial-restore implementation retained only a formatted message.
func rev4641VaultFailure(s *State) {
	s.syncFailed(&partialRestoreError{message: fmt.Sprintf(s.messages.Tools.BackupSecretsFailedFmt, s.messages.VaultKeyLost)})
}
