package battle

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type TacticRangeConstraint struct {
	TacticRanges []flatdata.TacticRange `json:"TacticRanges"`
	IncludeType  IncludeType            `json:"IncludeType"`
}
