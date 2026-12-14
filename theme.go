package csvi

import (
	"github.com/hymkor/csvi/internal/ansi"
)

type colorSet struct {
	On  string
	Off string
}

type colorStyle struct {
	Cursor, Even, Odd colorSet
}

type Theme struct {
	Body    *colorStyle
	Head    *colorStyle
	Message string
}

var DefaultTheme = &Theme{
	Body: &colorStyle{
		Cursor: colorSet{On: "\x1B[107;30m", Off: "\x1B[49;39m"},
		Even:   colorSet{On: "\x1B[48;5;235;39m", Off: "\x1B[49m"},
		Odd:    colorSet{On: "\x1B[49;39m"},
	},
	Head: &colorStyle{
		Cursor: colorSet{On: "\x1B[107;30m", Off: "\x1B[49;36m"},
		Even:   colorSet{On: "\x1B[48;5;235;36m", Off: "\x1B[49m"},
		Odd:    colorSet{On: "\x1B[49;36m"},
	},
	Message: ansi.YELLOW,
}

var RevertTheme = &Theme{
	Body: &colorStyle{
		Cursor: colorSet{On: "\x1B[40;37m", Off: "\x1B[49;39m"},
		Even:   colorSet{On: "\x1B[48;5;252;39m", Off: "\x1B[49m"},
		Odd:    colorSet{On: "\x1B[49;39m"},
	},
	Head: &colorStyle{
		Cursor: colorSet{On: "\x1B[40;36m", Off: "\x1B[49;36m"},
		Even:   colorSet{On: "\x1B[48;5;252;36m", Off: "\x1B[49m"},
		Odd:    colorSet{On: "\x1B[49;36m"},
	},
	Message: ansi.YELLOW,
}

var BoldTheme = &Theme{
	Body: &colorStyle{
		Cursor: colorSet{On: "\x1B[107;30;22m", Off: "\x1B[49;39m"},
		Even:   colorSet{On: "\x1B[48;5;235;39;1m", Off: "\x1B[22;49m"},
		Odd:    colorSet{On: "\x1B[49;39;1m", Off: "\x1B[22m"},
	},
	Head: &colorStyle{
		Cursor: colorSet{On: "\x1B[107;30;22m", Off: "\x1B[49;36m"},
		Even:   colorSet{On: "\x1B[48;5;235;36;1m", Off: "\x1B[22;49m"},
		Odd:    colorSet{On: "\x1B[49;36;1m", Off: "\x1B[22m"},
	},
	Message: ansi.YELLOW,
}

var monoChromeStyle = &colorStyle{
	Cursor: colorSet{On: "\x1B[7m", Off: "\x1B[0m"},
	Even:   colorSet{On: "\x1B[0m"},
	Odd:    colorSet{On: "\x1B[0m"},
}

var MonoTheme = &Theme{
	Body: monoChromeStyle,
	Head: monoChromeStyle,
}
