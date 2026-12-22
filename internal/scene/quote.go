package scene

import (
	"strings"
	"unicode/utf8"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	quoteMargin     = 2
	quoteLineHeight = font.ReadingHeight + 1
	// Five lines leave a page its margins and its lines room to breathe
	linesPerPage = 5

	// A page stays for a moment to find it and then for its words, at the pace of reading aloud
	secondsPerPage = 1.6
	secondsPerWord = 0.45
	// authorWords is what the author's name counts as, however long it is
	authorWords       = 4
	pageFadeSeconds   = 0.3
	maxQuoteLines     = 60
	openingMarkHeight = 6
	openingMarkGap    = 4
	authorGap         = 4
	authorRuleWidth   = 9
	authorRuleGap     = 4
)

var openingMark = [openingMarkHeight]string{
	"..##...##",
	".##...##.",
	"##...##..",
	"####.####",
	"####.####",
	".##...##.",
}

// quote is today's quote, a page at a time, and then its author. It keeps the quote it began with, because
// the day may change while it is being read.
type quote struct {
	started   bool
	firstTick uint64

	text, author wrapped
	pages        [maxQuoteLines]quotePage
	pageCount    int
}

// quotePage is what is on the panel at one time.
type quotePage struct {
	firstLine, lineCount int
	hasAuthor            bool
	seconds              float64
}

func (s *quote) Draw(f *frame.Frame, in *Inputs) {
	f.Clear()
	if !s.started {
		if isBlank(in.Quote) {
			return
		}
		s.started, s.firstTick = true, in.Tick
		s.lay(in.Quote)
	}

	index, sinceTurned, untilTurned := s.pageAt(s.elapsedSeconds(in))
	level := 1.0
	if index > 0 {
		level = min(level, sinceTurned/pageFadeSeconds)
	}
	if index < s.pageCount-1 {
		level = min(level, untilTurned/pageFadeSeconds)
	}
	s.drawPage(f, index, uint8(255*level))
}

// Done reports whether the last page has been up for as long as it takes to read. A quote that is switched
// off has nothing to show and is done at once.
func (s *quote) Done(in *Inputs) bool {
	if !s.started {
		return isBlank(in.Quote)
	}
	total := 0.0
	for _, page := range s.pages[:s.pageCount] {
		total += page.seconds
	}
	return s.elapsedSeconds(in) >= total
}

func isBlank(quote Quote) bool {
	return strings.TrimSpace(quote.Text) == ""
}

func (s *quote) elapsedSeconds(in *Inputs) float64 {
	return float64(in.Tick-s.firstTick) / float64(in.TicksPerSecond)
}

// pageAt returns which page is up, for how long it has been, and how long it still stays. The last one stays
// for good.
func (s *quote) pageAt(elapsed float64) (index int, sinceTurned, untilTurned float64) {
	for index < s.pageCount-1 && elapsed >= s.pages[index].seconds {
		elapsed -= s.pages[index].seconds
		index++
	}
	return index, elapsed, s.pages[index].seconds - elapsed
}

// lay divides the quote into pages of about the same length. The author goes under the last lines, or on a
// page of their own when there is no room.
func (s *quote) lay(quote Quote) {
	const width = frame.Width - 2*quoteMargin
	s.text.wrap(quote.Text, width)
	s.author.wrap(quote.Author, width)

	// The opening mark takes the place of one line on the first page
	pageCount := (s.text.count + 1 + linesPerPage - 1) / linesPerPage
	for line := 0; line < s.text.count; {
		pagesLeft := pageCount - s.pageCount
		linesLeft := s.text.count - line
		if s.pageCount == 0 {
			linesLeft++
		}
		lineCount := (linesLeft + pagesLeft - 1) / pagesLeft
		if s.pageCount == 0 {
			lineCount = max(1, lineCount-1)
		}
		s.addPage(quotePage{firstLine: line, lineCount: lineCount})
		line += lineCount
	}

	if s.author.count == 0 {
		return
	}
	last := &s.pages[s.pageCount-1]
	last.hasAuthor = true
	if s.pageHeight(s.pageCount-1) > frame.Height-2*quoteMargin {
		last.hasAuthor = false
		s.addPage(quotePage{hasAuthor: true})
	}
	s.pages[s.pageCount-1].seconds += authorWords * secondsPerWord
}

func (s *quote) addPage(page quotePage) {
	words := 0
	for _, line := range s.text.lines[page.firstLine:][:page.lineCount] {
		words += strings.Count(line, " ") + 1
	}
	page.seconds = secondsPerPage + secondsPerWord*float64(words)
	s.pages[s.pageCount] = page
	s.pageCount++
}

// pageHeight returns the rows a page takes, from the top of its first line to the baseline of its last.
func (s *quote) pageHeight(index int) int {
	page := &s.pages[index]
	height := linesHeight(page.lineCount)
	if index == 0 {
		height += openingMarkHeight + openingMarkGap
	}
	if page.hasAuthor {
		height += 1 + authorRuleGap + linesHeight(s.author.count)
		if page.lineCount > 0 {
			height += authorGap
		}
	}
	return height
}

func linesHeight(count int) int {
	const descenders = 2
	if count == 0 {
		return 0
	}
	return count*quoteLineHeight - (quoteLineHeight - font.ReadingHeight) - descenders
}

func (s *quote) drawPage(f *frame.Frame, index int, level uint8) {
	page := &s.pages[index]
	y := (frame.Height - s.pageHeight(index)) / 2

	if index == 0 {
		drawOpeningMark(f, quoteMargin, y, accentColor.Scaled(level))
		y += openingMarkHeight + openingMarkGap
	}
	for _, line := range s.text.lines[page.firstLine:][:page.lineCount] {
		font.Reading.Draw(f, quoteMargin, y, line, textColor.Scaled(level))
		y += quoteLineHeight
	}
	if !page.hasAuthor {
		return
	}

	if page.lineCount > 0 {
		y += linesHeight(1) - quoteLineHeight + authorGap
	}
	f.FillRect(quoteMargin, y, authorRuleWidth, 1, accentColor.Scaled(level))
	y += 1 + authorRuleGap
	for _, line := range s.author.lines[:s.author.count] {
		font.Reading.Draw(f, quoteMargin, y, line, accentColor.Scaled(level))
		y += quoteLineHeight
	}
}

func drawOpeningMark(f *frame.Frame, x, y int, color frame.Color) {
	for row, pixels := range openingMark {
		for column := range len(pixels) {
			if pixels[column] == '#' {
				f.Set(x+column, y+row, color)
			}
		}
	}
}

// wrapped is a text broken into lines of the reading face. The lines are parts of the text itself, so that
// wrapping allocates nothing.
type wrapped struct {
	lines [maxQuoteLines]string
	count int
}

// wrap breaks text between words into lines no wider than width. A word too long for a line is broken where
// the line ends. Text past the last line there is room for is left out.
func (w *wrapped) wrap(text string, width int) {
	w.count = 0
	text = strings.TrimSpace(text)
	for text != "" && w.count < len(w.lines) {
		end := lineEnd(text, width)
		w.lines[w.count] = strings.TrimRight(text[:end], " ")
		w.count++
		text = strings.TrimLeft(text[end:], " ")
	}
}

// lineEnd returns how many bytes of text the first line takes.
func lineEnd(text string, width int) int {
	afterSpace := 0
	inked := -font.Gap
	for index := 0; index < len(text); {
		character, size := utf8.DecodeRuneInString(text[index:])
		inked += font.Reading.Width(text[index : index+size])
		if character != ' ' && inked > width {
			if afterSpace > 0 {
				return afterSpace
			}
			// At least one character a line, or a width too small for any would never end
			return max(index, size)
		}
		index += size
		if character == ' ' {
			afterSpace = index
		}
	}
	return len(text)
}
