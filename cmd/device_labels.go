package cmd

import "github.com/d-led/guitar-modeler-mcp/internal/devices"

// deviceChoices are the proper names of the devices a preset can be written for,
// with the id each label stands for: a person picks "Yamaha THR-II" and the
// writer is handed "thr".
func deviceChoices(targets []string) (labels []string, ids map[string]string) {
	ids = make(map[string]string, len(targets))
	labels = make([]string, 0, len(targets))
	for _, target := range targets {
		label := devices.Describe(target)
		labels = append(labels, label)
		ids[label] = target
	}
	return labels, ids
}

// deviceID is the id behind a label the wizard recorded, or the answer itself
// when the person typed an id or gave it as a flag.
func deviceID(label string) string {
	if _, ids := deviceChoices(configurableDevices()); ids[label] != "" {
		return ids[label]
	}
	return label
}
