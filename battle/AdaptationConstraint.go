package battle

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type AdaptationConstraint struct {
	AdaptationType   flatdata.StatType                `json:"AdaptationType"`
	AdaptationValues []flatdata.TerrainAdaptationStat `json:"AdaptationValues"`
	IncludeType      IncludeType                      `json:"IncludeType"`
}
