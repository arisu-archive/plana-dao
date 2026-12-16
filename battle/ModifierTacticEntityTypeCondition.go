package battle

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type ModifierTacticEntityTypeCondition struct {
	TacticEntityTypeList []flatdata.TacticEntityType `json:"TacticEntityTypeList"`
}
