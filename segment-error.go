package main

import (
	"strconv"

	pwl "github.com/justjanne/powerline-go/powerline"
)

const (
	ErrorSymbol = "\uEA87 "
)

func segmentError(p *powerline) []pwl.Segment {
	if p.cfg.PrevError == 0 {
		return []pwl.Segment{}
	}

	return []pwl.Segment{{
		Name:       "error",
		Content:    ErrorSymbol + strconv.Itoa(p.cfg.PrevError),
		Foreground: p.theme.CmdFailedFg,
		Background: p.theme.CmdFailedBg,
	}}
}
