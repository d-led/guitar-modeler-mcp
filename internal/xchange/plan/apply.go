package plan

import (
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Apply walks the report's entries against the preset's blocks. An entry that
// does not travel is returned as one line naming the block and the reason; every
// other entry is handed to place, and a refusal it returns becomes such a line
// too. A device encoder therefore reports a loss exactly the same way as the
// others instead of repeating the walk.
func Apply(report Report, blocks map[string]xchange.Block, place func(Entry, xchange.Block) error) []string {
	var lost []string
	for _, entry := range report.Entries {
		block, known := blocks[entry.Block]
		switch {
		case !entry.Matched || entry.Target == "":
			lost = append(lost, entry.Block+": "+entry.ReasonText())
		case !known:
			lost = append(lost, entry.Block+": not in the neutral preset")
		default:
			if err := place(entry, block); err != nil {
				lost = append(lost, fmt.Sprintf("%s: %v", entry.Block, err))
			}
		}
	}
	return lost
}
