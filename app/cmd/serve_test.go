package cmd

import "testing"

func TestRedactDSN(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "url dsn masks password",
			in:   "postgres://www:secret@10.108.3.1:5432/bvg?sslmode=disable",
			want: "postgres://www:xxxxx@10.108.3.1:5432/bvg?sslmode=disable",
		},
		{
			name: "key value dsn masks password",
			in:   "host=localhost user=www password=secret dbname=bvg",
			want: "host=localhost user=www password=***** dbname=bvg",
		},
		{
			name: "url dsn without password unchanged",
			in:   "postgres://www@10.108.3.1:5432/bvg?sslmode=disable",
			want: "postgres://www@10.108.3.1:5432/bvg?sslmode=disable",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := redactDSN(tt.in); got != tt.want {
				t.Fatalf("redactDSN(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
