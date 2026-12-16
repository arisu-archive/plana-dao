package battle

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type TacticRoleCondition struct {
	TacticRoleList []flatdata.TacticRole `json:"TacticRoleList"`
}
