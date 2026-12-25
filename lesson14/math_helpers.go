package health

func ShouldRetry(statusCode, attempt, maxAttempt int) bool {
	if attempt >= maxAttempt {
		return false
	}

	return statusCode >= 500 || statusCode == 429
}