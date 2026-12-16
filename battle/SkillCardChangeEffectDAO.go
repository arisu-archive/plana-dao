package battle

import (
	"encoding/json"

	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type SkillCardChangeEffectDAO struct {
	LogicEffectDAOBase
	EndCondition         flatdata.EndCondition `json:"EndCondition"`
	EndConditionArgument int32                 `json:"EndConditionArgument"`
	Dispellable          bool                  `json:"Dispellable"`
	SucceedSkillLevel    SucceedSkillLevel     `json:"SucceedSkillLevel"`
}

func (*SkillCardChangeEffectDAO) isLogicEffectDAO() {}

func (v SkillCardChangeEffectDAO) MarshalJSON() ([]byte, error) {
	type alias SkillCardChangeEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "SkillCardChangeEffectDAO",
		alias:              alias(v),
	})
}
