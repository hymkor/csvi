package csvi

import (
	"github.com/hymkor/csvi/internal/ansi"
)

type colorSet struct {
	On  string
	Off string
	Rev string
}

func (c *colorSet) Revert() *colorSet {
	if c.Rev == "" {
		return c
	}
	return &colorSet{
		On:  c.Rev,
		Off: c.Off,
		Rev: c.On,
	}
}

type colorStyle struct {
	Cursor, Even, Odd colorSet
}

func (v *colorStyle) Revert() *colorStyle {
	return &colorStyle{
		Cursor: *v.Cursor.Revert(),
		Even:   *v.Even.Revert(),
		Odd:    *v.Odd.Revert(),
	}
}

type Theme struct {
	Body    *colorStyle
	Head    *colorStyle
	Message string
}

func (theme *Theme) Revert() *Theme {
	return &Theme{
		Body:    theme.Body.Revert(),
		Head:    theme.Head.Revert(),
		Message: theme.Message,
	}
}

var DefaultTheme = &Theme{
	Body: &colorStyle{
		Cursor: colorSet{On: "\x1B[107;30;22m", Off: "\x1B[49;39m", Rev: "\x1B[40;37m"},
		Even:   colorSet{On: "\x1B[48;5;235;39m", Off: "\x1B[22;49m", Rev: "\x1B[48;5;252;39m"},
		Odd:    colorSet{On: "\x1B[49;39m", Off: "\x1B[22m"},
	},
	Head: &colorStyle{
		Cursor: colorSet{On: "\x1B[107;30;22m", Off: "\x1B[49;36m", Rev: "\x1B[40;36m"},
		Even:   colorSet{On: "\x1B[48;5;235;36m", Off: "\x1B[22;49m", Rev: "\x1B[48;5;252;36m"},
		Odd:    colorSet{On: "\x1B[49;36m", Off: "\x1B[22m"},
	},
	Message: ansi.YELLOW,
}

var BoldTheme = &Theme{
	Body: &colorStyle{
		Cursor: colorSet{On: "\x1B[107;30;22m", Off: "\x1B[49;39m", Rev: "\x1B[40;37m"},
		Even:   colorSet{On: "\x1B[48;5;235;39;1m", Off: "\x1B[22;49m", Rev: "\x1B[48;5;252;39m"},
		Odd:    colorSet{On: "\x1B[49;39;1m", Off: "\x1B[22m"},
	},
	Head: &colorStyle{
		Cursor: colorSet{On: "\x1B[107;30;22m", Off: "\x1B[49;36m", Rev: "\x1B[40;36m"},
		Even:   colorSet{On: "\x1B[48;5;235;36;1m", Off: "\x1B[22;49m", Rev: "\x1B[48;5;252;36m"},
		Odd:    colorSet{On: "\x1B[49;36;1m", Off: "\x1B[22m"},
	},
	Message: ansi.YELLOW,
}

var monoChromeStyle = &colorStyle{
	Cursor: colorSet{On: "\x1B[7m", Off: "\x1B[0m"},
	Even:   colorSet{On: "\x1B[0m", Off: "\x1B[0m"},
	Odd:    colorSet{On: "\x1B[0m", Off: "\x1B[0m"},
}

var MonoTheme = &Theme{
	Body:    monoChromeStyle,
	Head:    monoChromeStyle,
	Message: "",
}
