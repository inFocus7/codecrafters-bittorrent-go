package encoder

import (
	"reflect"
	"testing"
)

func TestEncodeIntegers(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    []byte
		wantErr bool
		errMsg  string
	}{
		{
			name:  "encodes 0",
			input: 0,
			want:  []byte(`i0e`),
		},
		{
			name:  "encodes positive integer",
			input: 10,
			want:  []byte(`i10e`),
		},
		{
			name:  "encodes negative integer",
			input: -10,
			want:  []byte(`i-10e`),
		},
		{
			name:    "errors on invalid input",
			input:   "test",
			wantErr: true,
			errMsg:  "data is not an integer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := encodeInteger(tt.input)
			if err != nil {
				if !tt.wantErr {
					t.Errorf("Unexpected error: %v", err)
				}
				if err.Error() != tt.errMsg {
					t.Errorf("Expected: %s, got: %s", tt.errMsg, err.Error())
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Expected: %s, got: %s", tt.want, got)
			}
		})
	}

}
