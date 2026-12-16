package battle

type BounceConditionCheckTiming int32

const (
	BounceConditionCheckTiming_Default           BounceConditionCheckTiming = 0
	BounceConditionCheckTiming_AfterHitAbilities BounceConditionCheckTiming = 1
	BounceConditionCheckTiming_AfterFixedDelay   BounceConditionCheckTiming = 2
)
