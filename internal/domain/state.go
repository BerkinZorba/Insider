package domain

// CanTransition reports whether the lifecycle has an edge from one state to
// another. The caller must enforce the due time, lease and attempt checks that
// apply to the transition.
func CanTransition(from, to Status) bool {
	switch from {
	case StatusPending, StatusScheduled, StatusRetrying:
		return to == StatusQueued || to == StatusCancelled
	case StatusQueued:
		return to == StatusProcessing || to == StatusCancelled
	case StatusProcessing:
		return to == StatusQueued || to == StatusDelivered || to == StatusRetrying || to == StatusFailed
	default:
		return false
	}
}
