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
