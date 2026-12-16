package battle

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type TagConstraint struct {
	IncludeType IncludeType    `json:"IncludeType"`
	TagNamesInt []flatdata.Tag `json:"TagNamesInt"`
}
