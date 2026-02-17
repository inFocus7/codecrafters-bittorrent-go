package encoder

import (
	"reflect"
	"testing"
)

func TestEncodeDictionary(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    []byte
		wantErr bool
		errMsg  string
	}{
		{
			name:  "encodes empty dictionary",
			input: map[string]interface{}{},
			want:  []byte(`de`),
		},
		{
			name:  "encodes dictionary with one element",
			input: map[string]interface{}{"foo": "bar"},
			want:  []byte(`d3:foo3:bare`),
		},
		{
			name:  "encodes dictionary with multiple elements",
			input: map[string]interface{}{"foo": "bar", "baz": 123},
			want:  []byte(`d3:bazi123e3:foo3:bare`),
		},
		{
			name:  "encodes dictionary with nested elements",
			input: map[string]interface{}{"foo": []interface{}{1, 2, 3}, "bar": map[string]interface{}{"baz": "test"}},
			want:  []byte(`d3:bard3:baz4:teste3:fooli1ei2ei3eee`),
		},
		{
			name:    "errors on invalid input",
			input:   123,
			wantErr: true,
			errMsg:  "data is not a dictionary",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := encodeDictionary(tt.input)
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
