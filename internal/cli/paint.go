package cli

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// tone is what a color means. The colors are the 16 of the terminal, which the user already chose to be
// readable, and what they say is always written too.
type tone int

const (
	usual tone = iota
	faint
	good
	news
	doubtful
	bad
	asking
	naming
	heading
)

var styles = map[tone]ansi.Style{
	usual:    ansi.NewStyle(),
	faint:    ansi.NewStyle().Faint(),
	good:     ansi.NewStyle().ForegroundColor(ansi.Green),
	news:     ansi.NewStyle().ForegroundColor(ansi.Blue),
	doubtful: ansi.NewStyle().ForegroundColor(ansi.Yellow),
	bad:      ansi.NewStyle().ForegroundColor(ansi.Red),
	asking:   ansi.NewStyle().ForegroundColor(ansi.Magenta),
	naming:   ansi.NewStyle().ForegroundColor(ansi.Cyan),
	heading:  ansi.NewStyle().Bold(),
}

// mark begins a message in a terminal, and says what kind it is.
type mark struct {
	symbol string
	tone   tone
}

var (
	done     = mark{"+", good}
	notice   = mark{"*", news}
	warning  = mark{"!", doubtful}
	failure  = mark{"x", bad}
	question = mark{"?", asking}
)

// besideMark is as wide as a mark and the space after it.
const besideMark = "    "

func (o Output) paint(text string, chosen tone) string {
	if !o.HasColor || chosen == usual || text == "" {
		return text
	}
	return styles[chosen].Styled(text)
}

func (o Output) drawMark(chosen mark) string {
	return o.paint("["+chosen.symbol+"]", chosen.tone)
}

// say writes a message. The prefix is for programs.
func (o Output) say(chosen mark, prefix, text string) {
	if !o.IsTerminal {
		fmt.Fprintln(o, prefix, text)
		return
	}
	fmt.Fprintln(o, o.drawMark(chosen), o.arrange(text))
}

// arrange keeps the other lines of a message beside its mark, and hangs from it the ones of a list.
func (o Output) arrange(text string) string {
	lines := strings.Split(o.highlight(text), "\n")
	for i, line := range lines[1:] {
		item, isItem := strings.CutPrefix(line, "  ")
		if isItem {
			item = o.paint("└", faint) + " " + item
		}
		lines[i+1] = strings.TrimRight(besideMark+item, " ")
	}
	return strings.Join(lines, "\n")
}

// hang writes what belongs to the message before it.
func (o Output) hang(text string) {
	if !o.IsTerminal {
		fmt.Fprintln(o, "  "+text)
		return
	}
	fmt.Fprintln(o, besideMark+o.paint("└", faint), o.highlight(text))
}

// point writes where to go after an error.
func (o Output) point(text string) {
	if !o.IsTerminal {
		fmt.Fprintln(o, text)
		return
	}
	o.hang(text)
}

// quoted finds 'alpha' and 'Reese's Options', and not the apostrophe of "Elo's".
var quoted = regexp.MustCompile(`(^|[\s(])'(\S|\S[^\n]*?\S)'($|[\s).,:;?!])`)

// highlight puts names in brackets. A command keeps its quotes, because it is there to be copied.
func (o Output) highlight(text string) string {
	return quoted.ReplaceAllStringFunc(text, func(found string) string {
		parts := quoted.FindStringSubmatch(found)
		name := o.paint("["+parts[2]+"]", naming)
		if strings.HasPrefix(parts[2], "elo ") {
			name = "'" + o.paint(parts[2], naming) + "'"
		}
		return parts[1] + name + parts[3]
	})
}

// ask leaves the cursor after the question, for the answer.
func (o Output) ask(text, hint string) {
	if !o.IsTerminal {
		fmt.Fprint(o, text, hint, " ")
		return
	}
	fmt.Fprint(o, o.drawMark(question), " ", o.arrange(text), hint, " ")
}

func (o Output) offer(text string, options []string) {
	if !o.IsTerminal {
		fmt.Fprintln(o, text)
	}
	if o.IsTerminal {
		fmt.Fprintln(o, o.drawMark(question), o.arrange(text))
	}
	for i, option := range options {
		fmt.Fprintln(o, o.number(i+1), option)
	}
}

func (o Output) number(position int) string {
	if !o.IsTerminal {
		return fmt.Sprintf("  %d)", position)
	}
	return besideMark + o.paint(fmt.Sprintf("[%d]", position), naming)
}

func (o Output) title(parts ...string) string {
	var drawn strings.Builder
	for _, part := range parts {
		drawn.WriteString(o.paint("─[", faint) + " " + o.paint(part, heading) + " " + o.paint("]", faint))
	}
	return drawn.String()
}

// fact writes a text such as "Active instance: alpha".
func (o Output) fact(text string) {
	if !o.IsTerminal {
		fmt.Fprintln(o, text)
		return
	}
	fmt.Fprintln(o, o.title(strings.SplitN(text, ": ", 2)...))
}

// counted finds titles such as "Files identified: 3".
var counted = regexp.MustCompile(`^(\S.*): (\d+)$`)

// head writes the title of a table.
func (o Output) head(text string) {
	if !o.IsTerminal {
		fmt.Fprintf(o, "%s\n\n", text)
		return
	}
	fmt.Fprintln(o, o.line(text))
}

// block writes several lines: titles, the items of each one, and notes.
func (o Output) block(text string) {
	if !o.IsTerminal {
		fmt.Fprintln(o, text)
		return
	}
	for line := range strings.SplitSeq(text, "\n") {
		fmt.Fprintln(o, o.line(line))
	}
}

func (o Output) line(text string) string {
	if text == "" || strings.HasPrefix(text, " ") {
		return text
	}
	if name, isTitle := strings.CutSuffix(text, ":"); isTitle {
		return o.title(name)
	}
	if parts := counted.FindStringSubmatch(text); parts != nil {
		return o.title(parts[1:]...)
	}
	return o.drawMark(notice) + " " + o.highlight(text)
}

// detail writes what belongs to a title, one label in each line.
func (o Output) detail(details [][2]string) {
	longest := 0
	for _, line := range details {
		longest = max(longest, ansi.StringWidth(line[0]))
	}
	for _, line := range details {
		if !o.IsTerminal {
			fmt.Fprintf(o, "  %s: %s\n", line[0], line[1])
			continue
		}
		space := strings.Repeat(" ", longest-ansi.StringWidth(line[0]))
		fmt.Fprintln(o, " ", o.paint("["+line[0]+"]", naming)+space, line[1])
	}
}

func (o Output) list(text string, items []string) {
	if !o.IsTerminal {
		fmt.Fprintln(o, strings.Join(append([]string{text}, items...), "\n"))
		return
	}
	fmt.Fprintln(o, o.title(text))
	for _, item := range items {
		fmt.Fprintln(o, " ", o.paint("["+item+"]", naming))
	}
}

// choice writes one of several options, and tells whether it is the one in use.
func (o Output) choice(isCurrent bool, text string) {
	symbol, chosen := " ", faint
	if isCurrent {
		symbol, chosen = "*", good
	}
	if !o.IsTerminal {
		fmt.Fprintln(o, symbol, text)
		return
	}
	fmt.Fprintln(o, " ", o.paint("["+symbol+"]", chosen), text)
}
