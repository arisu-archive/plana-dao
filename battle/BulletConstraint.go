package battle

import (
	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type BulletConstraint struct {
	BulletType  flatdata.BulletType `json:"BulletType"`
	IncludeType IncludeType         `json:"IncludeType"`
}

func (BulletConstraint) MemoryPackUnmanaged() {}
