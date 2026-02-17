package encoder

import (
	"reflect"
	"testing"
)

func TestEncodeLists(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    []byte
		wantErr bool
		errMsg  string
	}{
		{
			name:  "encodes empty list",
			input: []interface{}{},
			want:  []byte(`le`),
		},
		{
			name:  "encodes list with one element",
			input: []interface{}{1},
			want:  []byte(`li1ee`),
		},
		{
			name:  "encodes list with multiple elements",
			input: []interface{}{1, 2, 3},
			want:  []byte(`li1ei2ei3ee`),
		},
		{
			name:  "encodes list with nested elements",
			input: []interface{}{1, []interface{}{2, 3}},
			want:  []byte(`li1eli2ei3eee`),
		},
		{
			name:    "errors on invalid input",
			input:   "test",
			wantErr: true,
			errMsg:  "data is not a list",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := encodeList(tt.input)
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
