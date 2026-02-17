package decoder

import "testing"

func TestDecodeByteString(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		output  string
		offset  int
		wantErr bool
		errMsg  string
	}{
		{
			name:    "decodes empty string",
			input:   "0:",
			output:  "",
			offset:  2,
			wantErr: false,
		},
		{
			name:    "decodes full string",
			input:   "5:hello",
			output:  "hello",
			offset:  7,
			wantErr: false,
		},
		{
			name:    "decodes partial string",
			input:   "4:helloi",
			output:  "hell",
			offset:  6,
			wantErr: false,
		},
		{
			name:    "errors when length > content",
			input:   "5:hell",
			output:  "",
			offset:  -1,
			wantErr: true,
			errMsg:  "content length overflow",
		},
		{
			name:    "errors when length is negative",
			input:   "-1:hello",
			output:  "",
			offset:  -1,
			wantErr: true,
			errMsg:  "negative content length is not allowed",
		},
		{
			name:    "errors when there is no ':' separator",
			input:   "5hello",
			output:  "",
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

			if got != test.output {
				t.Errorf("DecodeByteString() got = %v, want %v", got, test.output)
			}
			if offset != test.offset {
				t.Errorf("DecodeByteString() offset = %v, want %v", offset, test.offset)
			}
		})
	}
}
