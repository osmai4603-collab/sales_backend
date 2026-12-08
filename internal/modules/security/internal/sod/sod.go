package sod

import "github.com/google/uuid"

func Conflicts(action string, creatorID, approverID uuid.UUID) bool {
	if creatorID == uuid.Nil || approverID == uuid.Nil {
		return false
	}
	if creatorID != approverID {
		return false
	}
	switch action {
	case "approve_invoice", "approve_exceptional_discount", "approve_discount":
		return true
	default:
		return false
	}
}
