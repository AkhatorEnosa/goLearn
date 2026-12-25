package health

import "testing"

type testCase struct {
		name string
		statusCode int
		attempt int
		maxAttempts int
		want bool
}

func TestShouldRetry(t *testing.T) {
	cases := []testCase{
		{name: "server error within limit", statusCode: 503, attempt: 1, maxAttempts: 3, want: true},
		{name: "rate limited within limit", statusCode: 429, attempt: 0, maxAttempts: 3, want: true},
		{name: "client error not retried", statusCode: 404, attempt: 0, maxAttempts: 3, want: false},
		{name: "max attempts reached", statusCode: 500, attempt: 3, maxAttempts: 3, want: false},
		{name: "200_OK", statusCode: 200, attempt: 0, maxAttempts: 3, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ShouldRetry(tc.statusCode, tc.attempt, tc.maxAttempts)
			if got != tc.want {
				t.Fatalf("ShouldRetry(%d, %d, %d) = %v, want %v", tc.statusCode, tc.attempt, tc.maxAttempts, got, tc.want)
			}
		})
	}
}