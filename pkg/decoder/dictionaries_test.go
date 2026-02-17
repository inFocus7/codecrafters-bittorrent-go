package decoder

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDecodeDictionary(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		output  map[string]interface{}
		offset  int
		wantErr bool
		errMsg  string
	}{
		{
			name:   "decodes empty dictionary",
			input:  "de",
			output: map[string]interface{}{},
			offset: 2,
		},
		{
			name:   "decodes dictionary with one element (string)",
			input:  "d3:foo3:bare",
			output: map[string]interface{}{"foo": json.RawMessage(`"bar"`)},
			offset: 12,
		},
		{
			name:   "decodes dictionary with one element (int)",
			input:  "d3:fooi32ee",
			output: map[string]interface{}{"foo": 32},
			offset: 11,
		},
		{
			name:   "decodes dictionary with one element (list)",
			input:  "d3:fooli1eee",
			output: map[string]interface{}{"foo": []interface{}{1}},
			offset: 12,
		},
		{
			name:  "decodes dictionary with one element (dictionary, nested)",
			input: "d3:food3:bar4:trueee",
			output: map[string]interface{}{
				"foo": map[string]interface{}{
					"bar": json.RawMessage(`"true"`),
				},
			},
			offset: 20,
		},
		{
			name:  "decodes multiple elements (complex)",
			input: "d3:abc3:def3:fool3:bar3:baz3:baxe3:mapd4:test4:true4:vestl4:worn6:gotteneee",
			output: map[string]interface{}{
				"abc": json.RawMessage(`"def"`),
				"foo": []interface{}{json.RawMessage(`"bar"`), json.RawMessage(`"baz"`), json.RawMessage(`"bax"`)},
				"map": map[string]interface{}{
					"test": json.RawMessage(`"true"`),
					"vest": []interface{}{json.RawMessage(`"worn"`), json.RawMessage(`"gotten"`)},
				},
			},
			offset: 75,
		},
		{
			name:  "decodes partial dictionary",
			input: "d3:foo3:barei32",
			output: map[string]interface{}{
				"foo": json.RawMessage(`"bar"`),
			},
			offset: 12,
		},
		{
			name:    "errors on missing 'e' terminator",
			input:   "d3:foo3:bar",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "dictionary bencoding missing 'e' terminator",
		},
		{
			name:    "errors on invalid dictionary key (int)",
			input:   "di32e3:bare",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "dictionary keys must be strings",
		},
		{
			name:    "errors on invalid dictionary key (list)",
			input:   "dl3:fooe3:bare",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "dictionary keys must be strings",
		},
		{
			name:    "errors on invalid dictionary key (dict)",
			input:   "dd1:a1:be3:bare",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "dictionary keys must be strings",
		},
		{
			name:    "errors when missing value",
			input:   "d3:fooe",
			output:  nil,
			offset:  -1,
			wantErr: true,
			// occurs since it's trying to parse the values following "foo", which is "e" which does not match a valid encoding type
			errMsg: "unknown encoding type",
		},
		{
			name:    "errors when value invalid",
			input:   "d3:fooie",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "invalid integer format",
		},
		{
			name:    "errors on duplicate keys",
			input:   "d3:foo3:bar3:foo3:baze",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "duplicate dictionary key",
		},
		{
			name:    "errors due to unsorted keys",
			input:   "d1:b4:true1:a4:truee",
			output:  nil,
			offset:  -1,
			wantErr: true,
			errMsg:  "dictionary keys must be sorted lexicographically",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, offset, err := DecodeDictionary(test.input)
			if err != nil {
				if !test.wantErr {
					t.Errorf("Unexpected error: %v", err)
				}
				if err.Error() != test.errMsg {
					t.Errorf("got: %s, want: %s", err.Error(), test.errMsg)
				}
			}

			if !reflect.DeepEqual(got, test.output) {
				t.Errorf("got: %v, want: %v", got, test.output)
			}
			if offset != test.offset {
				t.Errorf("DecodeInteger() offset = %v, want %v", offset, test.offset)
			}
		})
	}
}
