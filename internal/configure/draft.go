package configure

import "github.com/d-led/guitar-modeler-mcp/internal/sketch"

// Draft turns the answers into the device's draft, named by the player's choice or
// by the answers themselves. The CLI and the smarter chat both come through here,
// so a sentence and the flags cannot drift apart.
func Draft(answers Answers, model, name string, options ...sketch.Option) (sketch.Result, error) {
	rec, err := Build(answers)
	if err != nil {
		return sketch.Result{}, err
	}
	catalogDevice, err := sketch.Device(answers.Device, model)
	if err != nil {
		return sketch.Result{}, err
	}
	return sketch.FromRecipe(rec, nil, catalogDevice, sketch.Name(name, Name(answers)), options...)
}
