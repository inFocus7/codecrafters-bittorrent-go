package decoder

import "testing"

func TestDecodeInteger(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		output  int
		offset  int
		wantErr bool
		errMsg  string
	}{
		{
			name:   "decodes 0",
			input:  "i0e",
			output: 0,
			offset: 3,
		},
		{
			name:    "decodes positive integer",
			input:   "i10e",
			output:  10,
			offset:  4,
			wantErr: false,
		},
		{
			name:   "decodes negative integer",
			input:  "i-10e",
			output: -10,
			offset: 5,
		},
		{
			name:   "decodes partial integer",
			input:  "i10ei",
			output: 10,
			offset: 4,
		},
		{
			name:    "errors on leading zero",
			input:   "i02e",
			output:  0,
			offset:  -1,
			wantErr: true,
			errMsg:  "leading zeros are not allowed in bencoded integers",
		},
		{
			name:    "errors on negative zero",
			input:   "i-0e",
			output:  0,
			offset:  -1,
			wantErr: true,
			errMsg:  "negative zero is not allowed in bencoded integers",
		},
		{
			name:    "errors when containing non-digit character",
			input:   "i1a0e",
			output:  0,
			offset:  -1,
			wantErr: true,
			errMsg:  "strconv.Atoi: parsing \"1a0\": invalid syntax",
		},
		{
			name:    "errors when missing 'e' terminator",
			input:   "i10",
			output:  0,
			offset:  -1,
			wantErr: true,
			errMsg:  "integer bencoding missing 'e' terminator",
		},
		{
			name:    "errors when missing 'e' terminator and content",
			input:   "i",
			output:  0,
			offset:  -1,
			wantErr: true,
			errMsg:  "invalid integer format",
		},
		{
			name:    "errors when content is empty",
			input:   "ie",
			output:  0,
			offset:  -1,
			wantErr: true,
			errMsg:  "invalid integer format",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, offset, err := decodeInteger(test.input)
			if err != nil {
				if !test.wantErr {
					t.Errorf("Unexpected error: %v", err)
				}
				if err.Error() != test.errMsg {
					t.Errorf("Expected: %s, got: %s", test.errMsg, err.Error())
				}
			}

			if got != test.output {
				t.Errorf("DecodeInteger() got = %v, want %v", got, test.output)
			}
			if offset != test.offset {
				t.Errorf("DecodeInteger() offset = %v, want %v", offset, test.offset)
			}
		})
	}
}
