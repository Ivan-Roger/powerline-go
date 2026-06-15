package main

import (
	pwl "github.com/justjanne/powerline-go/powerline"
)

const (
	PromptSymbol      = "$"
	PromptColorPassed = uint8(10)
	PromptColorFailed = uint8(196)
)

func segmentPrompt(p *powerline) []pwl.Segment {
	color := PromptColorPassed
	condensed := true
	if p.cfg.PrevError != 0 && !p.cfg.StaticPromptIndicator {
		color = PromptColorFailed
		condensed = false
	}

	return []pwl.Segment{{
		Name:                  "prompt",
		Content:               "",
		Foreground:            15,
		TransparentBackground: true,
		SeparatorForeground:   color,
		Separator:             PromptSymbol,
		Condensed:             condensed,
	}}
}
