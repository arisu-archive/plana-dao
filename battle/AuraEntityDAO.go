package battle

type AuraEntityDAO interface {
	isAuraEntityDAO()
}

type AuraEntityDAOBase struct {
	SkillEntityDAOBase
	AttachSpawnTarget                  bool                   `json:"AttachSpawnTarget"`
	RotateEntityDirectionEveryFrame    bool                   `json:"RotateEntityDirectionEveryFrame"`
	ApplyOffsetRotateEntityDirection   bool                   `json:"ApplyOffsetRotateEntityDirection"`
	RemoveEntityIfAttachSpawnTargetDie bool                   `json:"RemoveEntityIfAttachSpawnTargetDie"`
	Duration                           int32                  `json:"Duration"`
	Interval                           int32                  `json:"Interval"`
	RemoveEntityIfSameEntitySpawn      SameAuraCheckCondition `json:"RemoveEntityIfSameEntitySpawn"`
	RemoveEntityIfSkillCancel          bool                   `json:"RemoveEntityIfSkillCancel"`
	MovingAreaOption                   MovingAreaOptions      `json:"MovingAreaOption"`
	HitCheckByTargetCenter             bool                   `json:"HitCheckByTargetCenter"`
	AreaAbilities                      []SkillAbilityDAO      `json:"AreaAbilities"`
}
