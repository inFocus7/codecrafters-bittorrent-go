package decoder

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDecodeList(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		output  []interface{}
		offset  int
		wantErr bool
		errMsg  string
	}{
		{
			name:   "decodes empty list",
			input:  "le",
			output: []interface{}{},
			offset: 2,
		},
		{
			name:   "decodes list with one element",
			input:  "li1ee",
			output: []interface{}{1},
			offset: 5,
		},
		{
			name:  "decodes list with multiple elements",
			input: "l7:bencodei-20ee",
			output: []interface{}{
				json.RawMessage(`"bencode"`),
				-20,
			},
			offset: 16,
		},
		{
			name:  "decodes complex list",
			input: "li1el5:helloi-50eel2:hiee",
			output: []interface{}{
				1,
				[]any{json.RawMessage(`"hello"`), -50},
				[]any{json.RawMessage(`"hi"`)},
			},
			offset: 25,
		},
		{
			name:  "decodes partial list",
			input: "li1e5:helloei1e",
			output: []interface{}{
				1,
				json.RawMessage(`"hello"`),
			},
			offset: 12,
		},
		{ // todo: should it return a partial parse?
			name:    "errors on missing 'e' terminator",
			input:   "li1e",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "missing 'e' at the end of the list",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, offset, err := decodeList(test.input)
			if err != nil {
				if !test.wantErr {
					t.Errorf("Unexpected error: %v", err)
				}
				if err.Error() != test.errMsg {
					t.Errorf("got: %s, want: %s", err.Error(), test.errMsg)
				}
			}

			if eq := reflect.DeepEqual(got, test.output); !eq {
				t.Errorf("got: %v, want: %v", got, test.output)
			}
			if offset != test.offset {
				t.Errorf("DecodeInteger() offset = %v, want %v", offset, test.offset)
			}
		})
	}
}
