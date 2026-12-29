package stage

import (
	"encoding/json"

	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"
)

type GroundCommandBattleUIControl struct {
	GroundCommandBase
	ControlTarget     flatdata.BattleUIPart     `json:"ControlTarget"`
	ControlParameters []*AdditioinalUIParameter `json:"ControlParameters"`
	TargetUI          flatdata.BattleUIPart     `json:"TargetUI"`
	Parameters        []*AdditioinalUIParameter `json:"Parameters"`
}

func (*GroundCommandBattleUIControl) isGroundCommand() {}

func (v GroundCommandBattleUIControl) MarshalJSON() ([]byte, error) {
	type alias GroundCommandBattleUIControl
	return json.Marshal(struct {
		MemoryPackJSONType string `json:"$type"`
		alias
	}{
		MemoryPackJSONType: "GroundCommandBattleUIControl",
		alias:              alias(v),
	})
}
