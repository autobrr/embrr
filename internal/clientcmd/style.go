package clientcmd

type colour string

const (
	bold  colour = "1"
	red   colour = "31"
	green colour = "32"
)

// style colours s for the terminal on stderr, where every message but the link is printed. It is
// plain when stderr is not a terminal, NO_COLOR is set (https://no-color.org) or TERM is dumb.
func (a *App) style(c colour, s string) string {
	if !a.ErrTTY || a.Getenv("NO_COLOR") != "" || a.Getenv("TERM") == "dumb" {
		return s
	}

	return "\x1b[" + string(c) + "m" + s + "\x1b[0m"
}
