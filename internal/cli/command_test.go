package cli

import (
	"testing"
)

func TestCommand_Validate(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		args      []string
		arguments []Argument
		want      map[string]any
		wantErr   bool
	}{
		{
			name: "valid string and integer arguments",
			args: []string{"hello", "42"},
			arguments: []Argument{
				{name: "message", valueType: String},
				{name: "count", valueType: Int},
			},
			want: map[string]any{"message": "hello", "count": 42},
		},
		{
			name:      "wrong number of arguments",
			args:      []string{"hello"},
			arguments: []Argument{{name: "message", valueType: String}, {name: "count", valueType: Int}},
			wantErr:   true,
		},
		{
			name:      "invalid integer argument",
			args:      []string{"many"},
			arguments: []Argument{{name: "count", valueType: Int}},
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command := Command{usage: "<message> <count>"}
			for _, argument := range tt.arguments {
				command.AddArgument(argument.name, argument.valueType)
			}
			got, gotErr := command.Validate(tt.args)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Validate() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Validate() succeeded unexpectedly")
			}
			if got == nil || len(got.values) != len(tt.want) {
				t.Errorf("Validate() = %v, want %v", got, tt.want)
				return
			}
			for key, want := range tt.want {
				if value, ok := got.values[key]; !ok || value != want {
					t.Errorf("Validate()[%q] = %v, want %v", key, value, want)
				}
			}
		})
	}
}
