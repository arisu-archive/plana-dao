package battle_test

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/arisu-archive/plana-flatbuffers/go/flatdata"

	memorypack "github.com/arisu-archive/memorypack-go/v2"

	"github.com/arisu-archive/plana-dao/battle"
)

// Independent numeric enum IDs verified from the original JP 1.75.479435 DiffableCs sources.
const (
	jpTargetSortCriteriaStat     int32 = 11 // MX/Logic/Skills/TargetSortCriteria.cs: Stat = 11
	jpTargetSortOrderHighest     int32 = 1  // MX/Logic/BattleEntities/TargetSortOrder.cs: Highest = 1
	jpAutoUseConditionHpUnder    int32 = 2  // MX/Logic/Skills/AutoUseConditionType.cs: HpUnder = 2
	jpModifierCheckTargetAlly    int32 = 2  // MX/Logic/Data/ModifierCheckTarget.cs: CasterAlly = 2
	jpExtraStatTypeTargetMaxHP   int32 = 4  // MX/Logic/Skills/ExtraStatType.cs: TargetMaxHP = 4
	jpManualSkillTypeEventBuff   int32 = 3  // MX/Logic/Skills/Manual/ManualSkillTypes.cs: EventBuff = 3
	jpSkillTypeEx                int32 = 1  // MX/Logic/Skills/SkillType.cs: Ex = 1
	jpLogicEffectCategoryBuff    int32 = 3  // FlatData/LogicEffectCategory.cs: Buff = 3
	jpEndConditionDuration       int32 = 0  // FlatData/EndCondition.cs: Duration = 0
	jpEndConditionHitCount       int32 = 4  // FlatData/EndCondition.cs: HitCount = 4
	jpEndConditionNone           int32 = 5  // FlatData/EndCondition.cs: None = 5
	jpFlatStatTypeAttackPower    int32 = 2  // FlatData/StatType.cs: AttackPower = 2
	jpFlatStatTypeDefensePower   int32 = 3  // FlatData/StatType.cs: DefensePower = 3
	jpFlatStatTypeHealPower      int32 = 4  // FlatData/StatType.cs: HealPower = 4
	jpFlatStatTypeMoveSpeed      int32 = 13 // FlatData/StatType.cs: MoveSpeed = 13
	jpBounceTimingDefault        int32 = 0  // MX/Logic/Data/BounceConditionCheckTiming.cs: 0 (source spelling preserved)
	jpBounceTimingAfterHit       int32 = 1  // MX/Logic/Data/BounceConditionCheckTiming.cs: AfterHitAbilities = 1
	jpBounceTimingAfterFixedWait int32 = 2  // MX/Logic/Data/BounceConditionCheckTiming.cs: AfterFixedDelay = 2
)

func mustWriteObjectHeader(t *testing.T, w *memorypack.Writer, memberCount int) {
	t.Helper()
	if err := w.WriteObjectHeader(memberCount); err != nil {
		t.Fatalf("WriteObjectHeader(%d): %v", memberCount, err)
	}
}

func marshalJSONMap(t *testing.T, value any) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal(%T): %v", value, err)
	}
	var doc map[string]any
	if unmarshalErr := json.Unmarshal(encoded, &doc); unmarshalErr != nil {
		t.Fatalf("json.Unmarshal: %v", unmarshalErr)
	}
	return doc
}

func assertJSONNumber(t *testing.T, doc map[string]any, key string, want int64) {
	t.Helper()
	raw, ok := doc[key]
	if !ok {
		t.Fatalf("JSON object missing key %q", key)
	}
	num, ok := raw.(float64)
	if !ok {
		t.Fatalf("JSON field %q = %T (%v), want numeric JSON value %d", key, raw, raw, want)
	}
	if int64(num) != want || float64(int64(num)) != num {
		t.Fatalf("JSON field %q = %v, want %d", key, num, want)
	}
}

func buildTargetSortRuleWire(t *testing.T, isValid, randomSelect bool) []byte {
	t.Helper()
	w := memorypack.NewWriter(64)
	mustWriteObjectHeader(t, w, 8)
	w.WriteBool(isValid)                    // 0: IsValid (leading)
	w.WriteInt32(jpTargetSortCriteriaStat)  // 1: SortCriteria (11 = Stat)
	w.WriteInt32(jpFlatStatTypeAttackPower) // 2: SortStat (2 = FlatData.StatType.AttackPower)
	w.WriteString("AttackPower")            // 3: SortParameter
	w.WriteInt32(jpTargetSortOrderHighest)  // 4: OrderBy (1 = Highest)
	w.WriteInt32(2)                         // 5: Reindexing
	w.WriteInt32(3)                         // 6: AllowedSummonedCount
	w.WriteBool(randomSelect)               // 7: RandomTargetSelect
	return append([]byte(nil), w.GetBytes()...)
}

func assertTargetSortRule(t *testing.T, got battle.TargetSortRule, wantIsValid, wantRandom bool) {
	t.Helper()
	if got.IsValid != wantIsValid {
		t.Errorf("IsValid = %v, want %v", got.IsValid, wantIsValid)
	}
	if got.RandomTargetSelect != wantRandom {
		t.Errorf("RandomTargetSelect = %v, want %v", got.RandomTargetSelect, wantRandom)
	}
	if int32(got.SortCriteria) != jpTargetSortCriteriaStat {
		t.Errorf("SortCriteria = %d, want numeric %d", got.SortCriteria, jpTargetSortCriteriaStat)
	}
	if got.SortCriteria != battle.TargetSortCriteria_Stat {
		t.Errorf("SortCriteria = %d, want TargetSortCriteria_Stat (%d)", got.SortCriteria, battle.TargetSortCriteria_Stat)
	}
	if int32(got.SortStat) != jpFlatStatTypeAttackPower {
		t.Errorf("SortStat = %d, want numeric %d", got.SortStat, jpFlatStatTypeAttackPower)
	}
	if got.SortStat != flatdata.StatTypeAttackPower {
		t.Errorf("SortStat = %d, want flatdata.StatTypeAttackPower (%d)", got.SortStat, flatdata.StatTypeAttackPower)
	}
	if got.SortParameter == nil || *got.SortParameter != "AttackPower" {
		t.Errorf("SortParameter = %v, want %q", got.SortParameter, "AttackPower")
	}
	if int32(got.OrderBy) != jpTargetSortOrderHighest || got.OrderBy != battle.TargetSortOrder_Highest {
		t.Errorf("OrderBy = %d, want TargetSortOrder_Highest (%d)", got.OrderBy, jpTargetSortOrderHighest)
	}
	if got.Reindexing != 2 || got.AllowedSummonedCount != 3 {
		t.Errorf("Reindexing=%d AllowedSummonedCount=%d, want 2 and 3", got.Reindexing, got.AllowedSummonedCount)
	}
}

func TestTargetSortRuleLeadingIsValid(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeFor[battle.TargetSortRule]()
	if typ.Field(0).Name != "IsValid" {
		t.Fatalf("TargetSortRule first field = %q, want %q", typ.Field(0).Name, "IsValid")
	}
	if int32(battle.TargetSortCriteria_Stat) != jpTargetSortCriteriaStat {
		t.Errorf("TargetSortCriteria_Stat = %d, want %d", battle.TargetSortCriteria_Stat, jpTargetSortCriteriaStat)
	}
	if int32(battle.TargetSortOrder_Highest) != jpTargetSortOrderHighest {
		t.Errorf("TargetSortOrder_Highest = %d, want %d", battle.TargetSortOrder_Highest, jpTargetSortOrderHighest)
	}

	cases := []struct {
		name         string
		isValid      bool
		randomSelect bool
	}{
		{name: "leading_true_trailing_false", isValid: true, randomSelect: false},
		{name: "leading_false_trailing_true", isValid: false, randomSelect: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			raw := buildTargetSortRuleWire(t, tc.isValid, tc.randomSelect)
			r := memorypack.NewReader(raw)
			var got battle.TargetSortRule
			if err := r.ReadValue(&got); err != nil {
				t.Fatalf("ReadValue(TargetSortRule): %v", err)
			}
			if r.Remaining() != 0 {
				t.Fatalf("Remaining() = %d, want 0", r.Remaining())
			}
			assertTargetSortRule(t, got, tc.isValid, tc.randomSelect)

			doc := marshalJSONMap(t, got)
			assertJSONNumber(t, doc, "SortCriteria", int64(jpTargetSortCriteriaStat))
			assertJSONNumber(t, doc, "SortStat", int64(jpFlatStatTypeAttackPower))
			assertJSONNumber(t, doc, "OrderBy", int64(jpTargetSortOrderHighest))
		})
	}
}

func TestAutoUseRuleDAOTrailingIsValid(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeFor[battle.AutoUseRuleDAO]()
	lastIdx := typ.NumField() - 1
	if typ.Field(lastIdx).Name != "IsValid" {
		t.Fatalf("AutoUseRuleDAO last field = %q, want %q", typ.Field(lastIdx).Name, "IsValid")
	}
	if int32(battle.AutoUseConditionType_HpUnder) != jpAutoUseConditionHpUnder {
		t.Errorf("AutoUseConditionType_HpUnder = %d, want %d", battle.AutoUseConditionType_HpUnder, jpAutoUseConditionHpUnder)
	}
	if int32(battle.ModifierCheckTarget_CasterAlly) != jpModifierCheckTargetAlly {
		t.Errorf("ModifierCheckTarget_CasterAlly = %d, want %d", battle.ModifierCheckTarget_CasterAlly, jpModifierCheckTargetAlly)
	}

	w := memorypack.NewWriter(64)
	mustWriteObjectHeader(t, w, 11)
	w.WriteInt32(jpAutoUseConditionHpUnder) // 0: ConditionType (2 = HpUnder)
	w.WriteString("3000")                   // 1: ConditionArgument
	w.WriteInt32(jpModifierCheckTargetAlly) // 2: ConditionCheckTarget (2 = CasterAlly)
	w.WriteInt64(15000)                     // 3: CoolTimeNotTrigger
	w.WriteInt32(3)                         // 4: TryCount
	w.WriteBool(false)                      // 5: ResetTryCountUseSkill
	w.WriteInt32(10000)                     // 6: TriggerRate
	w.WriteInt32(5)                         // 7: MaxTriggerCount
	w.WriteBool(false)                      // 8: CheckMountStatus
	w.WriteNullCollectionHeader()           // 9: TryToUseSkillModifiers
	w.WriteBool(true)                       // 10: IsValid (trailing)

	r := memorypack.NewReader(w.GetBytes())
	var got battle.AutoUseRuleDAO
	if err := r.ReadValue(&got); err != nil {
		t.Fatalf("ReadValue(AutoUseRuleDAO): %v", err)
	}
	if r.Remaining() != 0 {
		t.Fatalf("Remaining() = %d, want 0", r.Remaining())
	}
	if int32(got.ConditionType) != jpAutoUseConditionHpUnder || got.ConditionType != battle.AutoUseConditionType_HpUnder {
		t.Errorf("ConditionType = %d, want AutoUseConditionType_HpUnder (%d)", got.ConditionType, jpAutoUseConditionHpUnder)
	}
	if got.ConditionArgument == nil || *got.ConditionArgument != "3000" {
		t.Errorf("ConditionArgument = %v, want %q", got.ConditionArgument, "3000")
	}
	if int32(got.ConditionCheckTarget) != jpModifierCheckTargetAlly || got.ConditionCheckTarget != battle.ModifierCheckTarget_CasterAlly {
		t.Errorf("ConditionCheckTarget = %d, want ModifierCheckTarget_CasterAlly (%d)", got.ConditionCheckTarget, jpModifierCheckTargetAlly)
	}
	if got.CoolTimeNotTrigger != 15000 || got.TryCount != 3 || got.TriggerRate != 10000 || got.MaxTriggerCount != 5 {
		t.Errorf("unexpected scalar fields: %+v", got)
	}
	if got.ResetTryCountUseSkill || got.CheckMountStatus {
		t.Errorf("earlier bools = (%v, %v), want (false, false)", got.ResetTryCountUseSkill, got.CheckMountStatus)
	}
	if !got.IsValid {
		t.Error("IsValid = false, want true")
	}

	doc := marshalJSONMap(t, got)
	assertJSONNumber(t, doc, "ConditionType", int64(jpAutoUseConditionHpUnder))
	assertJSONNumber(t, doc, "ConditionCheckTarget", int64(jpModifierCheckTargetAlly))
}

func writeLogicEffectBase(w *memorypack.Writer, groupID string) {
	w.WriteInt32(1)                         // 0: Level
	w.WriteString(groupID)                  // 1: GroupId
	w.WriteInt32(jpLogicEffectCategoryBuff) // 2: Category (3 = Buff)
	w.WriteString("Effect_Template")        // 3: TemplateId
	w.WriteInt32(2)                         // 4: Channel
	w.WriteInt64(10000)                     // 5: ApplyRate
	w.WriteString("Common_Shield")          // 6: CommonVisualId
	w.WriteUint32(42)                       // 7: CommonVisualHash
	w.WriteInt32(7)                         // 8: PriorityWhenSameFrame
	w.WriteBool(false)                      // 9: CanApplyTSAInteractingCharacter
	w.WriteBool(true)                       // 10: CanApplyNotAliveTarget
}

func buildDamagedLimitEffectWire(t *testing.T, limitAmount int64) []byte {
	t.Helper()
	w := memorypack.NewWriter(128)
	w.WriteUnionHeader(15) // DamagedLimitEffectDAO
	mustWriteObjectHeader(t, w, 18)
	writeLogicEffectBase(w, "CH0346_Ex01_Effect03")
	// DamagedLimitEffectDAO (7 fields)
	w.WriteInt64(limitAmount)                // 11: LimitAmount
	w.WriteInt64(5000)                       // 12: LimitHPRate
	w.WriteInt32(jpExtraStatTypeTargetMaxHP) // 13: ExtraStatType (4 = TargetMaxHP)
	w.WriteInt32(jpEndConditionHitCount)     // 14: EndCondition (4 = HitCount)
	w.WriteString("10")                      // 15: EndConditionArgumentFirst
	w.WriteNullCollectionHeader()            // 16: EndConditionArgumentSecond
	w.WriteBool(true)                        // 17: Dispellable
	return append([]byte(nil), w.GetBytes()...)
}

func buildStatChangeEffectWire(t *testing.T, statID, casterStatID int32) []byte {
	t.Helper()
	w := memorypack.NewWriter(192)
	w.WriteUnionHeader(59) // StatChangeEffectDAO
	mustWriteObjectHeader(t, w, 28)
	writeLogicEffectBase(w, "CH0346_StatChange")
	// StatChangeEffectDAO (17 fields)
	w.WriteInt32(statID)                 // 11: StatType
	w.WriteInt32(jpEndConditionDuration) // 12: EndCondition (0 = Duration)
	w.WriteString("30000")               // 13: EndConditionArgumentFirst
	w.WriteNullCollectionHeader()        // 14: EndConditionArgumentSecond
	w.WriteInt32(jpEndConditionNone)     // 15: RemoveCondition (5 = None)
	w.WriteNullCollectionHeader()        // 16: RemoveConditionArgumentFirst
	w.WriteNullCollectionHeader()        // 17: RemoveConditionArgumentSecond
	w.WriteInt64(2500)                   // 18: BaseAmount
	w.WriteInt64(1500)                   // 19: CasterCoefficientAmount
	w.WriteInt32(casterStatID)           // 20: CasterStatType
	w.WriteInt64(0)                      // 21: TargetCoefficientAmount
	w.WriteBool(true)                    // 22: Dispellable
	w.WriteBool(false)                   // 23: StackSameEffectApplied
	w.WriteInt32(1)                      // 24: StackSameEffectCount
	w.WriteBool(false)                   // 25: ExpireOldIfStackCountOver
	w.WriteNullCollectionHeader()        // 26: ChangeRateByCost
	w.WriteInt32(jpSkillTypeEx)          // 27: OverrideSkillType (1 = Ex)
	return append([]byte(nil), w.GetBytes()...)
}

func buildManualSkillWire(t *testing.T) []byte {
	t.Helper()
	w := memorypack.NewWriter(64)
	w.WriteUnionHeader(0) // ManualSkillDAO
	mustWriteObjectHeader(t, w, 4)
	w.WriteString("ManualBuff")              // 0: Name
	w.WriteString("SK_ManualBuff")           // 1: SkillDataKey
	w.WriteCollectionHeader(0)               // 2: Abilities
	w.WriteInt32(jpManualSkillTypeEventBuff) // 3: ManualSkillType (3 = EventBuff)
	return append([]byte(nil), w.GetBytes()...)
}

func buildSkillVisualWire(t *testing.T, duration float32) []byte {
	t.Helper()
	w := memorypack.NewWriter(128)
	mustWriteObjectHeader(t, w, 8)
	w.WriteString("VisualRoot")       // 0: Name
	w.WriteString("VK_CH0346_Ex01")   // 1: VisualDataKey
	w.WriteNullCollectionHeader()     // 2: GuidePrefabPath
	w.WriteCollectionHeader(0)        // 3: ActionEffects
	w.WriteNullCollectionHeader()     // 4: EntityEffects
	w.WriteNullCollectionHeader()     // 5: LogicEffectVisuals
	w.WriteNullCollectionHeader()     // 6: BattleItems
	w.WriteCollectionHeader(1)        // 7: ParticleEffectDatas (len 1)
	mustWriteObjectHeader(t, w, 5)    // ParticleEffectDAO
	w.WriteString("FX_Burst")         // 0: ParticleEffectName
	w.WriteString("Prefabs/FX_Burst") // 1: PrefabPath
	w.WriteFloat32(duration)          // 2: Duration
	w.WriteFloat32(0.25)              // 3: StartDelay
	w.WriteCollectionHeader(0)        // 4: LinkedEffectPrefabPaths
	return append([]byte(nil), w.GetBytes()...)
}

func TestDecodeLogicEffectRepresentativeAndNumericEnumJSON(t *testing.T) {
	t.Parallel()

	if int32(flatdata.LogicEffectCategoryBuff) != jpLogicEffectCategoryBuff {
		t.Errorf("LogicEffectCategoryBuff = %d, want %d", flatdata.LogicEffectCategoryBuff, jpLogicEffectCategoryBuff)
	}
	if int32(battle.ExtraStatType_TargetMaxHP) != jpExtraStatTypeTargetMaxHP {
		t.Errorf("ExtraStatType_TargetMaxHP = %d, want %d", battle.ExtraStatType_TargetMaxHP, jpExtraStatTypeTargetMaxHP)
	}
	if int32(flatdata.EndConditionHitCount) != jpEndConditionHitCount {
		t.Errorf("EndConditionHitCount = %d, want %d", flatdata.EndConditionHitCount, jpEndConditionHitCount)
	}

	raw := buildDamagedLimitEffectWire(t, 1)
	decoded, err := battle.DecodeLogicEffect(raw)
	if err != nil {
		t.Fatalf("DecodeLogicEffect: %v", err)
	}
	effect, ok := decoded.(*battle.DamagedLimitEffectDAO)
	if !ok {
		t.Fatalf("DecodeLogicEffect type = %T, want *battle.DamagedLimitEffectDAO", decoded)
	}
	if effect.Level != 1 || effect.GroupId == nil || *effect.GroupId != "CH0346_Ex01_Effect03" {
		t.Errorf("unexpected identity fields: Level=%d GroupId=%v", effect.Level, effect.GroupId)
	}
	if int32(effect.Category) != jpLogicEffectCategoryBuff || effect.Category != flatdata.LogicEffectCategoryBuff {
		t.Errorf("Category = %d, want LogicEffectCategoryBuff (%d)", effect.Category, jpLogicEffectCategoryBuff)
	}
	if effect.LimitAmount != 1 || effect.LimitHPRate != 5000 {
		t.Errorf("LimitAmount=%d LimitHPRate=%d, want 1 and 5000", effect.LimitAmount, effect.LimitHPRate)
	}
	if int32(effect.ExtraStatType) != jpExtraStatTypeTargetMaxHP || effect.ExtraStatType != battle.ExtraStatType_TargetMaxHP {
		t.Errorf("ExtraStatType = %d, want ExtraStatType_TargetMaxHP (%d)", effect.ExtraStatType, jpExtraStatTypeTargetMaxHP)
	}
	if int32(effect.EndCondition) != jpEndConditionHitCount || effect.EndCondition != flatdata.EndConditionHitCount {
		t.Errorf("EndCondition = %d, want EndConditionHitCount (%d)", effect.EndCondition, jpEndConditionHitCount)
	}
	if effect.EndConditionArgumentSecond != nil || !effect.Dispellable {
		t.Errorf("EndConditionArgumentSecond=%v Dispellable=%v, want nil and true", effect.EndConditionArgumentSecond, effect.Dispellable)
	}

	doc := marshalJSONMap(t, decoded)
	if doc["$type"] != "DamagedLimitEffectDAO" {
		t.Errorf("$type = %v, want %q", doc["$type"], "DamagedLimitEffectDAO")
	}
	assertJSONNumber(t, doc, "Category", int64(jpLogicEffectCategoryBuff))
	assertJSONNumber(t, doc, "ExtraStatType", int64(jpExtraStatTypeTargetMaxHP))
	assertJSONNumber(t, doc, "EndCondition", int64(jpEndConditionHitCount))
	assertJSONNumber(t, doc, "LimitAmount", 1)
}

func TestDecodeStatChangeEffectBattleStatIDs(t *testing.T) {
	t.Parallel()

	// Verify real battle FlatData.StatType values from FlatData/StatType.cs.
	if int32(flatdata.StatTypeAttackPower) != jpFlatStatTypeAttackPower {
		t.Errorf("flatdata.StatTypeAttackPower = %d, want %d", flatdata.StatTypeAttackPower, jpFlatStatTypeAttackPower)
	}
	if int32(flatdata.StatTypeDefensePower) != jpFlatStatTypeDefensePower {
		t.Errorf("flatdata.StatTypeDefensePower = %d, want %d", flatdata.StatTypeDefensePower, jpFlatStatTypeDefensePower)
	}
	if int32(flatdata.StatTypeHealPower) != jpFlatStatTypeHealPower {
		t.Errorf("flatdata.StatTypeHealPower = %d, want %d", flatdata.StatTypeHealPower, jpFlatStatTypeHealPower)
	}
	if name := flatdata.EnumNamesStatType[flatdata.StatTypeHealPower]; name != "HealPower" {
		t.Errorf("flatdata.EnumNamesStatType[StatTypeHealPower] = %q, want %q", name, "HealPower")
	}
	if int32(flatdata.StatTypeMoveSpeed) != jpFlatStatTypeMoveSpeed {
		t.Errorf("flatdata.StatTypeMoveSpeed = %d, want %d", flatdata.StatTypeMoveSpeed, jpFlatStatTypeMoveSpeed)
	}
	if int32(battle.SkillType_Ex) != jpSkillTypeEx {
		t.Errorf("battle.SkillType_Ex = %d, want %d", battle.SkillType_Ex, jpSkillTypeEx)
	}

	raw := buildStatChangeEffectWire(t, jpFlatStatTypeAttackPower, jpFlatStatTypeDefensePower)
	decoded, err := battle.DecodeLogicEffect(raw)
	if err != nil {
		t.Fatalf("DecodeLogicEffect(StatChangeEffectDAO): %v", err)
	}
	effect, ok := decoded.(*battle.StatChangeEffectDAO)
	if !ok {
		t.Fatalf("DecodeLogicEffect type = %T, want *battle.StatChangeEffectDAO", decoded)
	}
	if effect.StatType != flatdata.StatTypeAttackPower {
		t.Errorf("StatType = %d, want flatdata.StatTypeAttackPower (%d)", effect.StatType, jpFlatStatTypeAttackPower)
	}
	if effect.CasterStatType != flatdata.StatTypeDefensePower {
		t.Errorf("CasterStatType = %d, want flatdata.StatTypeDefensePower (%d)", effect.CasterStatType, jpFlatStatTypeDefensePower)
	}
	if effect.OverrideSkillType != battle.SkillType_Ex {
		t.Errorf("OverrideSkillType = %d, want SkillType_Ex (%d)", effect.OverrideSkillType, jpSkillTypeEx)
	}

	doc := marshalJSONMap(t, decoded)
	if doc["$type"] != "StatChangeEffectDAO" {
		t.Errorf("$type = %v, want %q", doc["$type"], "StatChangeEffectDAO")
	}
	assertJSONNumber(t, doc, "StatType", int64(jpFlatStatTypeAttackPower))
	assertJSONNumber(t, doc, "CasterStatType", int64(jpFlatStatTypeDefensePower))
	assertJSONNumber(t, doc, "OverrideSkillType", int64(jpSkillTypeEx))
}

func TestBounceConditionCheckTimingPreservesSourceSpelling(t *testing.T) {
	t.Parallel()

	//nolint:misspell // Original JP BounceConditionCheckTiming.cs intentionally declares Defualt = 0.
	if int32(battle.BounceConditionCheckTiming_Defualt) != jpBounceTimingDefault {
		t.Errorf("BounceConditionCheckTiming_Defualt = %d, want %d", battle.BounceConditionCheckTiming_Defualt, jpBounceTimingDefault) //nolint:misspell // Original JP enum spelling.
	}
	if int32(battle.BounceConditionCheckTiming_AfterHitAbilities) != jpBounceTimingAfterHit {
		t.Errorf("BounceConditionCheckTiming_AfterHitAbilities = %d, want %d", battle.BounceConditionCheckTiming_AfterHitAbilities, jpBounceTimingAfterHit)
	}
	if int32(battle.BounceConditionCheckTiming_AfterFixedDelay) != jpBounceTimingAfterFixedWait {
		t.Errorf("BounceConditionCheckTiming_AfterFixedDelay = %d, want %d", battle.BounceConditionCheckTiming_AfterFixedDelay, jpBounceTimingAfterFixedWait)
	}

	for _, want := range []int32{jpBounceTimingDefault, jpBounceTimingAfterHit, jpBounceTimingAfterFixedWait} {
		w := memorypack.NewWriter(8)
		w.WriteInt32(want)
		r := memorypack.NewReader(w.GetBytes())
		var got battle.BounceConditionCheckTiming
		if err := r.ReadValue(&got); err != nil {
			t.Fatalf("ReadValue(%d): %v", want, err)
		}
		if r.Remaining() != 0 || int32(got) != want {
			t.Fatalf("decoded=%d remaining=%d, want %d and 0", got, r.Remaining(), want)
		}
		encoded, err := json.Marshal(got)
		if err != nil {
			t.Fatalf("json.Marshal(%d): %v", want, err)
		}
		var numeric int32
		if unmarshalErr := json.Unmarshal(encoded, &numeric); unmarshalErr != nil || numeric != want {
			t.Fatalf("JSON = %s (decoded %d, err %v), want %d", encoded, numeric, unmarshalErr, want)
		}
	}
}

func TestDecodeSkillLogicRepresentative(t *testing.T) {
	t.Parallel()

	if int32(battle.ManualSkillTypes_EventBuff) != jpManualSkillTypeEventBuff {
		t.Errorf("ManualSkillTypes_EventBuff = %d, want %d", battle.ManualSkillTypes_EventBuff, jpManualSkillTypeEventBuff)
	}

	decoded, err := battle.DecodeSkillLogic(buildManualSkillWire(t))
	if err != nil {
		t.Fatalf("DecodeSkillLogic: %v", err)
	}
	skill, ok := decoded.(*battle.ManualSkillDAO)
	if !ok {
		t.Fatalf("DecodeSkillLogic type = %T, want *battle.ManualSkillDAO", decoded)
	}
	if skill.SkillDataKey == nil || *skill.SkillDataKey != "SK_ManualBuff" {
		t.Errorf("SkillDataKey = %v, want %q", skill.SkillDataKey, "SK_ManualBuff")
	}
	if int32(skill.ManualSkillType) != jpManualSkillTypeEventBuff || skill.ManualSkillType != battle.ManualSkillTypes_EventBuff {
		t.Errorf("ManualSkillType = %d, want ManualSkillTypes_EventBuff (%d)", skill.ManualSkillType, jpManualSkillTypeEventBuff)
	}

	doc := marshalJSONMap(t, decoded)
	if doc["$type"] != "ManualSkillDAO" {
		t.Errorf("$type = %v, want %q", doc["$type"], "ManualSkillDAO")
	}
	assertJSONNumber(t, doc, "ManualSkillType", int64(jpManualSkillTypeEventBuff))
}

func TestDecodeSkillVisualRepresentative(t *testing.T) {
	t.Parallel()

	visual, err := battle.DecodeSkillVisual(buildSkillVisualWire(t, 1.5))
	if err != nil {
		t.Fatalf("DecodeSkillVisual: %v", err)
	}
	if visual == nil || visual.VisualDataKey == nil || *visual.VisualDataKey != "VK_CH0346_Ex01" {
		t.Fatalf("unexpected SkillVisualDAO: %+v", visual)
	}
	if len(visual.ParticleEffectDatas) != 1 {
		t.Fatalf("len(ParticleEffectDatas) = %d, want 1", len(visual.ParticleEffectDatas))
	}
	particle := visual.ParticleEffectDatas[0]
	if particle.Duration != 1.5 || particle.StartDelay != 0.25 {
		t.Errorf("Duration=%v StartDelay=%v, want 1.5 and 0.25", particle.Duration, particle.StartDelay)
	}
}

func TestDecodeMalformedInputs(t *testing.T) {
	t.Parallel()

	validEffect := buildDamagedLimitEffectWire(t, 1)
	validSkill := buildManualSkillWire(t)
	validVisual := buildSkillVisualWire(t, 1.5)

	t.Run("logic_effect", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			data []byte
		}{
			{name: "empty", data: nil},
			{name: "truncated", data: validEffect[:6]},
			{name: "unknown_union_tag", data: []byte{249, 0}},
			{name: "trailing_bytes", data: append(append([]byte(nil), validEffect...), 0x00)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if _, err := battle.DecodeLogicEffect(tc.data); err == nil {
					t.Fatalf("DecodeLogicEffect(%s) succeeded, want error", tc.name)
				}
			})
		}
	})

	t.Run("skill_logic", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			data []byte
		}{
			{name: "empty", data: []byte{}},
			{name: "truncated", data: validSkill[:4]},
			{name: "unknown_union_tag", data: []byte{249, 0}},
			{name: "trailing_bytes", data: append(append([]byte(nil), validSkill...), 0x7f)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if _, err := battle.DecodeSkillLogic(tc.data); err == nil {
					t.Fatalf("DecodeSkillLogic(%s) succeeded, want error", tc.name)
				}
			})
		}
	})

	t.Run("skill_visual", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			data []byte
		}{
			{name: "empty", data: []byte{}},
			{name: "truncated", data: validVisual[:5]},
			{name: "trailing_bytes", data: append(append([]byte(nil), validVisual...), 0x01)},
			{name: "nan_float", data: buildSkillVisualWire(t, float32(math.NaN()))},
			{name: "pos_inf_float", data: buildSkillVisualWire(t, float32(math.Inf(1)))},
			{name: "neg_inf_float", data: buildSkillVisualWire(t, float32(math.Inf(-1)))},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if _, err := battle.DecodeSkillVisual(tc.data); err == nil {
					t.Fatalf("DecodeSkillVisual(%s) succeeded, want error", tc.name)
				}
			})
		}
	})
}
