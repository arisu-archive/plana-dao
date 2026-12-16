package battle

import (
	"encoding/json"
)

type ImmuneDamageInvokerWithoutLogicEffectIdEffectDAO struct {
	ImmuneInvokerLogicEffectIdCondtionEffectDAO
}

func (*ImmuneDamageInvokerWithoutLogicEffectIdEffectDAO) isLogicEffectDAO() {}

func (v ImmuneDamageInvokerWithoutLogicEffectIdEffectDAO) MarshalJSON() ([]byte, error) {
	type alias ImmuneDamageInvokerWithoutLogicEffectIdEffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "ImmuneDamageInvokerWithoutLogicEffectIdEffectDAO",
		alias:              alias(v),
	})
}
