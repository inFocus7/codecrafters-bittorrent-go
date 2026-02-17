package encoder

import (
	"reflect"
	"testing"
)

func TestEncodeByteStrings(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    []byte
		wantErr bool
		errMsg  string
	}{
		{
			name:  "encodes empty string",
			input: "",
			want:  []byte(`0:`),
		},
		{
			name:  "encodes empty byte slice",
			input: []byte{},
			want:  []byte(`0:`),
		},
		{
			name:  "encodes string",
			input: []byte(`test`),
			want:  []byte(`4:test`),
		},
		{
			name:    "errors on invalid input",
			input:   123,
			wantErr: true,
			errMsg:  "data is not a byte string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := encodeByteString(tt.input)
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
