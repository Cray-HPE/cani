package runtime

import "testing"

func TestJSONMerge(t *testing.T) {
	tests := []struct {
		name  string
		data  string
		patch string
		want  string
	}{
		{
			name:  "adds patch-only keys and overrides shared scalars",
			data:  `{"a":1,"b":2}`,
			patch: `{"b":3,"c":4}`,
			want:  `{"a":1,"b":3,"c":4}`,
		},
		{
			name:  "merges nested objects recursively",
			data:  `{"obj":{"x":1,"y":2}}`,
			patch: `{"obj":{"y":3,"z":4}}`,
			want:  `{"obj":{"x":1,"y":3,"z":4}}`,
		},
		{
			name:  "object value wins over scalar patch (type mismatch)",
			data:  `{"k":{"x":1}}`,
			patch: `{"k":5}`,
			want:  `{"k":{"x":1}}`,
		},
		{
			name:  "scalar value yields to object patch",
			data:  `{"k":1}`,
			patch: `{"k":{"x":2}}`,
			want:  `{"k":{"x":2}}`,
		},
		{
			name:  "preserves large integer formatting",
			data:  `{"id":123456789012345678}`,
			patch: `{}`,
			want:  `{"id":123456789012345678}`,
		},
		{
			name:  "nil data is treated as empty object",
			data:  ``,
			patch: `{"a":1}`,
			want:  `{"a":1}`,
		},
		{
			name:  "nil patch leaves data unchanged",
			data:  `{"a":1}`,
			patch: ``,
			want:  `{"a":1}`,
		},
		{
			name:  "union discriminator plus extra field",
			data:  `{"object_type":"dcim.interface","id":"abc"}`,
			patch: `{"url":"http://x"}`,
			want:  `{"id":"abc","object_type":"dcim.interface","url":"http://x"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := JSONMerge([]byte(tt.data), []byte(tt.patch))
			if err != nil {
				t.Fatalf("JSONMerge(%q, %q) returned error: %v", tt.data, tt.patch, err)
			}
			if string(got) != tt.want {
				t.Errorf("JSONMerge(%q, %q) = %q, want %q", tt.data, tt.patch, got, tt.want)
			}
		})
	}
}

func TestJSONMergeInvalidJSON(t *testing.T) {
	if _, err := JSONMerge([]byte(`{not json}`), []byte(`{}`)); err == nil {
		t.Error("expected error for invalid data JSON, got nil")
	}
	if _, err := JSONMerge([]byte(`{}`), []byte(`{not json}`)); err == nil {
		t.Error("expected error for invalid patch JSON, got nil")
	}
}
