package questionnaire

import (
	"github.com/mingslife/shadcn-mygo-website/catalog/registry"
)

func init() {
	registry.Add("questionnaire/demo", Demo)
	registry.Add("questionnaire/multiple", Multiple)
	registry.Add("questionnaire/freeform", Freeform)
	registry.Add("questionnaire/skip", Skip)
	registry.Add("questionnaire/shortcuts", Shortcuts)
	registry.Add("questionnaire/validation", Validation)
	registry.Add("questionnaire/controlled", Controlled)
	registry.Add("questionnaire/resume", Resume)
	registry.Add("questionnaire/conditional", Conditional)
	registry.Add("questionnaire/navigation-state", NavigationState)
	registry.Add("questionnaire/progress", Progress)
	registry.Add("questionnaire/animated", Animated)
	registry.Add("questionnaire/card", Card)
	registry.Add("questionnaire/dialog", Dialog)
}
