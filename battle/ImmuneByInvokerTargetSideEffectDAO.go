package battle

import (
	"encoding/json"

	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type ImmuneByInvokerTargetSideEffectDAO struct {
	ImmuneEffectBaseDAO
	ImmuneSkillType   *string           `json:"ImmuneSkillType"`
	ImmuneCategory    *string           `json:"ImmuneCategory"`
	TargetSide        []TargetSideId    `json:"TargetSide"`
	FloaterType       flatdata.FontType `json:"FloaterType"`
	ImmuneLogicEffect *string           `json:"ImmuneLogicEffect"`
}

func (*ImmuneByInvokerTargetSideEffectDAO) isLogicEffectDAO() {}

func (v ImmuneByInvokerTargetSideEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ImmuneByInvokerTargetSideEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ImmuneByInvokerTargetSideEffectDAO",
		alias:              alias(v),
	})
}
