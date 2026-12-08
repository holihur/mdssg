package highlight

import "strings"

func lexDiff(code string) string {
	e := &emitter{}
	for _, line := range strings.SplitAfter(code, "\n") {
		body := strings.TrimSuffix(line, "\n")
		switch {
		case strings.HasPrefix(body, "+++"), strings.HasPrefix(body, "---"), strings.HasPrefix(body, "@@"):
			e.add(kMeta, line)
		case strings.HasPrefix(body, "+"):
			e.add(kAdded, line)
		case strings.HasPrefix(body, "-"):
			e.add(kDeleted, line)
		default:
			e.add(kPlain, line)
		}
	}
	return e.html()
}
