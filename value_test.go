package boq

import "testing"

func TestGetTypeEnum(t *testing.T) {
	cases := []struct {
		value Value
		want  Type
	}{
		{NewInt(1), TypeInteger},
		{NewFloat(1.5), TypeFloat},
		{NewBool(true), TypeBoolean},
		{NewString("boq"), TypeString},
		{NullValue(), TypeNull},
		{NewArray([]Value{NewInt(1)}), TypeArray},
		{NewHash([]HashPair{{Key: NewString("n"), Value: NewInt(1)}}), TypeHash},
		{&Env{members: map[string]Value{"n": NewInt(1)}}, TypeEnv},
		{&Callable{inspect: "host function"}, TypeCallable},
		{Errorf("nope"), TypeHostError},
		{NewBytes([]byte("boq")), TypeBytes},
		{&HostObject{kind: "file", label: "notes.txt"}, TypeHostObject},
	}

	for _, tt := range cases {
		if got := tt.value.GetType(); got != tt.want {
			t.Errorf("%T GetType() = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func TestTypeStringIsDebugName(t *testing.T) {
	if TypeString.String() != "string" {
		t.Fatalf("TypeString.String() = %q", TypeString.String())
	}
	if TypeInteger == Type(0) && TypeInteger.String() != "integer" {
		t.Fatalf("TypeInteger.String() = %q", TypeInteger.String())
	}
}
