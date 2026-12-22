package config

import "testing"

func Test_getRequiredEnv(t *testing.T) {
	t.Setenv("TEST_STR", "foo")
	t.Setenv("TEST_EMPTY", "")

	tests := []struct {
		name    string
		key     string
		want    string
		wantErr bool
	}{
		{name: "existing key", key: "TEST_STR", want: "foo", wantErr: false},
		{name: "unset key", key: "UNSET", want: "", wantErr: true},
		{name: "empty key", key: "TEST_EMPTY", want: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := getRequiredEnv(tt.key)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("getRequiredEnv() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("getRequiredEnv() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("getRequiredEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_getEnv(t *testing.T) {
	t.Setenv("TEST_STR", "foo")
	t.Setenv("TEST_EMPTY", "")
	tests := []struct {
		name     string
		key      string
		fallback string
		want     string
	}{
		{name: "existing key", key: "TEST_STR", fallback: "bar", want: "foo"},
		{name: "unset key", key: "UNSET", fallback: "bar", want: "bar"},
		{name: "epty key", key: "TEST_EMPTY", fallback: "bar", want: "bar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getEnv(tt.key, tt.fallback)
			if got != tt.want {
				t.Errorf("getEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}
