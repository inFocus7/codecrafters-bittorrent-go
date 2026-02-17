package decoder

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDecodeByteString(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		output  json.RawMessage
		offset  int
		wantErr bool
		errMsg  string
	}{
		{
			name:    "decodes empty string",
			input:   "0:",
			output:  []byte(`""`),
			offset:  2,
			wantErr: false,
		},
		{
			name:    "decodes full string",
			input:   "5:hello",
			output:  []byte(`"hello"`),
			offset:  7,
			wantErr: false,
		},
		{
			name:    "decodes partial string",
			input:   "4:helloi",
			output:  []byte(`"hell"`),
			offset:  6,
			wantErr: false,
		},
		{
			name:    "errors when length > content",
			input:   "5:hell",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "content length overflow",
		},
		{
			name:    "errors when length is negative",
			input:   "-1:hello",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "negative content length is not allowed",
		},
		{
			name:    "errors when there is no ':' separator",
			input:   "5hello",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "strconv.Atoi: parsing \"5hello\": invalid syntax",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, offset, err := DecodeByteString(test.input)
			if err != nil {
				if !test.wantErr {
					t.Errorf("Unexpected error: %v", err)
				}
				if err.Error() != test.errMsg {
					t.Errorf("Expected: %s, got: %s", test.errMsg, err.Error())
				}
			}

			if !reflect.DeepEqual(got, test.output) {
				t.Errorf("Expected: %v, got: %v", test.output, got)
			}
			if offset != test.offset {
				t.Errorf("Expected offset: %d, got: %d", test.offset, offset)
			}
		})
	}
}
