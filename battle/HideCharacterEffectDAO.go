package battle

import (
	"encoding/json"

	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type HideCharacterEffectDAO struct {
	LogicEffectDAOBase
	EndCondition          flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument  int32                 `json:"EndConditionArgument"`
	IsDispellable         bool                  `json:"IsDispellable"`
	HideWhenCharacterDead bool                  `json:"HideWhenCharacterDead"`
}

func (*HideCharacterEffectDAO) isLogicEffectDAO() {}

func (v HideCharacterEffectDAO) MarshalJSON() ([]byte, error) {
	type alias HideCharacterEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "HideCharacterEffectDAO",
		alias:              alias(v),
	})
}
