package style

import "testing"

func TestColorizeshouldBeEmptyObject(t *testing.T) {
	got := Colorize(map[string]any{})

	expected := "{\n}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}

func TestColorizeshouldBeString(t *testing.T) {
	got := Colorize(map[string]any{
		"name": "Helder",
	})

	expected := "{\n  \"[cyan]name[-]\": \"[green]Helder[-]\"\n}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}

func TestColorizeshouldBeInteger(t *testing.T) {
	got := Colorize(map[string]any{
		"age": float64(35),
	})

	expected := "{\n  \"[cyan]age[-]\": [yellow]35[-]\n}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}

func TestColorizeshouldBeFloat(t *testing.T) {
	got := Colorize(map[string]any{
		"score": 10.5,
	})

	expected := "{\n  \"[cyan]score[-]\": [yellow]10.5[-]\n}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}

func TestColorizeshouldBeBoolean(t *testing.T) {
	got := Colorize(map[string]any{
		"active": true,
	})

	expected := "{\n  \"[cyan]active[-]\": [purple]true[-]\n}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}

func TestColorizeshouldBeNull(t *testing.T) {
	got := Colorize(map[string]any{
		"value": nil,
	})

	expected := "{\n  \"[cyan]value[-]\": [gray]null[-]\n}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}

func TestColorizeshouldBeArray(t *testing.T) {
	got := Colorize(map[string]any{
		"items": []any{
			"text",
			float64(1),
			true,
			nil,
		},
	})

	expected := "{\n" +
		"  \"[cyan]items[-]\": [\n" +
		"    \"[green]text[-]\",\n" +
		"    [yellow]1[-],\n" +
		"    [purple]true[-],\n" +
		"    [gray]null[-]\n" +
		"  ]\n" +
		"}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}

func TestColorizeshouldBeNestedObject(t *testing.T) {
	got := Colorize(map[string]any{
		"user": map[string]any{
			"name": "Helder",
			"age":  float64(35),
		},
	})

	expected := "{\n" +
		"  \"[cyan]user[-]\": {\n" +
		"    \"[cyan]age[-]\": [yellow]35[-],\n" +
		"    \"[cyan]name[-]\": \"[green]Helder[-]\"\n" +
		"  }\n" +
		"}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}

func TestColorizeshouldBeSortKeys(t *testing.T) {
	got := Colorize(map[string]any{
		"z": float64(1),
		"a": float64(2),
		"m": float64(3),
	})

	expected := "{\n" +
		"  \"[cyan]a[-]\": [yellow]2[-],\n" +
		"  \"[cyan]m[-]\": [yellow]3[-],\n" +
		"  \"[cyan]z[-]\": [yellow]1[-]\n" +
		"}"

	if got != expected {
		t.Fatalf("expected:\n%s\n\ngot:\n%s", expected, got)
	}
}
