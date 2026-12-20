package render

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"
)

// developerStyle defines the syntax-highlighting palette. It is deliberately
// small and shares the site's dark surface (#11151b) and warm amber accent
// (#ffb86b) so code blocks belong to the same visual system as the page.
func developerStyle() *chroma.Style {
	const (
		fg        = "#e8ebf0"
		bg        = "#11151b"
		amber     = "#ffb86b"
		softAmber = "#ffc98a"
		blue      = "#82aaff"
		sky       = "#7dd3fc"
		green     = "#9ece6a"
		coral     = "#f78c6c"
		muted     = "#8b96a8"
		punct     = "#a6afbd"
		violet    = "#c4a7ff"
		red       = "#ff7b72"
	)
	style, err := chroma.NewStyleBuilder("developer-dark").
		Add(chroma.Background, "bg:"+bg+" "+fg).
		Add(chroma.Text, fg).
		Add(chroma.Error, red).
		Add(chroma.Comment, "italic "+muted).
		Add(chroma.CommentPreproc, muted).
		Add(chroma.CommentSpecial, "bold "+muted).
		Add(chroma.Keyword, amber).
		Add(chroma.KeywordType, softAmber).
		Add(chroma.KeywordConstant, softAmber).
		Add(chroma.NameFunction, blue).
		Add(chroma.NameFunctionMagic, blue).
		Add(chroma.NameBuiltin, sky).
		Add(chroma.NameClass, softAmber).
		Add(chroma.NameDecorator, violet).
		Add(chroma.NameAttribute, blue).
		Add(chroma.NameTag, amber).
		Add(chroma.NameConstant, softAmber).
		Add(chroma.LiteralString, green).
		Add(chroma.LiteralStringEscape, sky).
		Add(chroma.LiteralNumber, coral).
		Add(chroma.Operator, punct).
		Add(chroma.Punctuation, punct).
		Add(chroma.GenericHeading, "bold "+amber).
		Add(chroma.GenericSubheading, amber).
		Add(chroma.GenericEmph, "italic").
		Add(chroma.GenericStrong, "bold").
		Add(chroma.GenericDeleted, red).
		Add(chroma.GenericInserted, green).
		Add(chroma.GenericError, red).
		Add(chroma.LineHighlight, "bg:#1b222c").
		Build()
	if err != nil {
		return styles.Fallback
	}
	return style
}
