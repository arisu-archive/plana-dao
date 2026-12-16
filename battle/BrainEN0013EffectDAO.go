package battle

import (
	"encoding/json"

	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type BrainEN0013EffectDAO struct {
	LogicEffectDAOBase
	CoreTagBlue             flatdata.Tag `json:"CoreTagBlue"`
	CoreTagRed              flatdata.Tag `json:"CoreTagRed"`
	CoreTagBlock            flatdata.Tag `json:"CoreTagBlock"`
	CoreTagReset            flatdata.Tag `json:"CoreTagReset"`
	DeadlineTemplateId      *string      `json:"DeadlineTemplateId"`
	ParryFailTemplateId     *string      `json:"ParryFailTemplateId"`
	ChainKillFrame          int32        `json:"ChainKillFrame"`
	ChainKillPenaltyGroupId *string      `json:"ChainKillPenaltyGroupId"`
	OverlapPenaltyGroupId   *string      `json:"OverlapPenaltyGroupId"`
	RewardForStudentGroupId *string      `json:"RewardForStudentGroupId"`
	RewardForSelfGroupId    *string      `json:"RewardForSelfGroupId"`
	StepUpGroupId           *string      `json:"StepUpGroupId"`
	StepMax                 int32        `json:"StepMax"`
	GroundBlueGroupId       *string      `json:"GroundBlueGroupId"`
	GroundRedGroupId        *string      `json:"GroundRedGroupId"`
	GroundNeutralGroupId    *string      `json:"GroundNeutralGroupId"`
}

func (*BrainEN0013EffectDAO) isLogicEffectDAO() {}

func (v BrainEN0013EffectDAO) MarshalJSON() ([]byte, error) {
	type alias BrainEN0013EffectDAO
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "BrainEN0013EffectDAO",
		alias:              alias(v),
	})
}
