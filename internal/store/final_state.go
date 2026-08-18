package store

import "fmt"

func validateParticipantFinal(final string) error {
	if final != FinalCommitted && final != FinalAborted {
		return fmt.Errorf("invalid final state %q", final)
	}
	return nil
}
