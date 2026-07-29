package style

import (
	"fmt"
	"sort"
	"strings"
)

func Colorize(src map[string]any) string {
	return renderJSON(src, 0)
}

func renderJSON(v any, indent int) string {
	switch value := v.(type) {

	case map[string]any:
		return renderObject(value, indent)

	case []any:
		return renderArray(value, indent)

	case string:
		return fmt.Sprintf(`"%s"`, "[green]"+value+"[-]")

	case float64:
		if value == float64(int64(value)) {
			return fmt.Sprintf("[yellow]%d[-]", int64(value))
		}
		return fmt.Sprintf("[yellow]%v[-]", value)

	case bool:
		return fmt.Sprintf("[purple]%t[-]", value)

	case nil:
		return "[gray]null[-]"

	default:
		return fmt.Sprintf("%v", value)
	}
}

func renderObject(obj map[string]any, indent int) string {
	var sb strings.Builder

	sb.WriteString("{\n")

	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for i, k := range keys {
		sb.WriteString(strings.Repeat("  ", indent+1))

		sb.WriteString(fmt.Sprintf(`"%s"`, "[cyan]"+k+"[-]"))
		sb.WriteString(": ")

		sb.WriteString(renderJSON(obj[k], indent+1))

		if i < len(keys)-1 {
			sb.WriteString(",")
		}

		sb.WriteString("\n")
	}

	sb.WriteString(strings.Repeat("  ", indent))
	sb.WriteString("}")

	return sb.String()
}

func renderArray(arr []any, indent int) string {
	var sb strings.Builder

	sb.WriteString("[\n")

	for i, v := range arr {
		sb.WriteString(strings.Repeat("  ", indent+1))
		sb.WriteString(renderJSON(v, indent+1))

		if i < len(arr)-1 {
			sb.WriteString(",")
		}

		sb.WriteString("\n")
	}

	sb.WriteString(strings.Repeat("  ", indent))
	sb.WriteString("]")

	return sb.String()
}
