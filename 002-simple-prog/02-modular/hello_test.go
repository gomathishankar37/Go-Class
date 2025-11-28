package hello

import "testing"

func TestGreet(t *testing.T) {
	want := "Hola, Alice"
	got := Greet("Alice")
	if got != want {
		t.Errorf("Greet(\"Alice\") = %q; want %q", got, want)
	}
}

func TestGreenMany(t *testing.T) {
	want := "Heyo, Bob, Carol!"
	got := GreetMany([]string{"Bob", "Carol"})
	if got != want {
		t.Errorf("GreetMany([\"Bob\", \"Carol\"]) = %q; want %q", got, want)
	}
}