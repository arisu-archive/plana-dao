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
	w.WriteBool(isValid)                                // 0: IsValid (leading)
	w.WriteInt32(int32(battle.TargetSortCriteria_Stat)) // 1: SortCriteria (11)
	w.WriteInt32(int32(flatdata.StatTypeAttackPower))   // 2: SortStat (0)
	w.WriteString("AttackPower")                        // 3: SortParameter
	w.WriteInt32(int32(battle.TargetSortOrder_Highest)) // 4: OrderBy (1)
	w.WriteInt32(2)                                     // 5: Reindexing
	w.WriteInt32(3)                                     // 6: AllowedSummonedCount
	w.WriteBool(randomSelect)                           // 7: RandomTargetSelect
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
	if got.SortCriteria != battle.TargetSortCriteria_Stat {
		t.Errorf("SortCriteria = %d, want %d", got.SortCriteria, battle.TargetSortCriteria_Stat)
	}
	if got.SortStat != flatdata.StatTypeAttackPower {
		t.Errorf("SortStat = %d, want %d", got.SortStat, flatdata.StatTypeAttackPower)
	}
	if got.SortParameter == nil || *got.SortParameter != "AttackPower" {
		t.Errorf("SortParameter = %v, want %q", got.SortParameter, "AttackPower")
	}
	if got.OrderBy != battle.TargetSortOrder_Highest {
		t.Errorf("OrderBy = %d, want %d", got.OrderBy, battle.TargetSortOrder_Highest)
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
			assertJSONNumber(t, doc, "SortCriteria", int64(battle.TargetSortCriteria_Stat))
			assertJSONNumber(t, doc, "SortStat", int64(flatdata.StatTypeAttackPower))
			assertJSONNumber(t, doc, "OrderBy", int64(battle.TargetSortOrder_Highest))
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

	w := memorypack.NewWriter(64)
	mustWriteObjectHeader(t, w, 11)
	w.WriteInt32(int32(battle.AutoUseConditionType_HpUnder))   // 0: ConditionType (2)
	w.WriteString("3000")                                      // 1: ConditionArgument
	w.WriteInt32(int32(battle.ModifierCheckTarget_CasterAlly)) // 2: ConditionCheckTarget (2)
	w.WriteInt64(15000)                                        // 3: CoolTimeNotTrigger
	w.WriteInt32(3)                                            // 4: TryCount
	w.WriteBool(false)                                         // 5: ResetTryCountUseSkill
	w.WriteInt32(10000)                                        // 6: TriggerRate
	w.WriteInt32(5)                                            // 7: MaxTriggerCount
	w.WriteBool(false)                                         // 8: CheckMountStatus
	w.WriteNullCollectionHeader()                              // 9: TryToUseSkillModifiers
	w.WriteBool(true)                                          // 10: IsValid (trailing)

	r := memorypack.NewReader(w.GetBytes())
	var got battle.AutoUseRuleDAO
	if err := r.ReadValue(&got); err != nil {
		t.Fatalf("ReadValue(AutoUseRuleDAO): %v", err)
	}
	if r.Remaining() != 0 {
		t.Fatalf("Remaining() = %d, want 0", r.Remaining())
	}
	if got.ConditionType != battle.AutoUseConditionType_HpUnder {
		t.Errorf("ConditionType = %d, want %d", got.ConditionType, battle.AutoUseConditionType_HpUnder)
	}
	if got.ConditionArgument == nil || *got.ConditionArgument != "3000" {
		t.Errorf("ConditionArgument = %v, want %q", got.ConditionArgument, "3000")
	}
	if got.ConditionCheckTarget != battle.ModifierCheckTarget_CasterAlly {
		t.Errorf("ConditionCheckTarget = %d, want %d", got.ConditionCheckTarget, battle.ModifierCheckTarget_CasterAlly)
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
	assertJSONNumber(t, doc, "ConditionType", int64(battle.AutoUseConditionType_HpUnder))
	assertJSONNumber(t, doc, "ConditionCheckTarget", int64(battle.ModifierCheckTarget_CasterAlly))
}

func buildDamagedLimitEffectWire(t *testing.T, limitAmount int64) []byte {
	t.Helper()
	w := memorypack.NewWriter(128)
	w.WriteUnionHeader(15) // DamagedLimitEffectDAO
	mustWriteObjectHeader(t, w, 18)
	// LogicEffectDAOBase (11 fields)
	w.WriteInt32(1)                                       // 0: Level
	w.WriteString("CH0346_Ex01_Effect03")                 // 1: GroupId
	w.WriteInt32(int32(flatdata.LogicEffectCategoryBuff)) // 2: Category (3)
	w.WriteString("DamagedLimit_Template")                // 3: TemplateId
	w.WriteInt32(2)                                       // 4: Channel
	w.WriteInt64(10000)                                   // 5: ApplyRate
	w.WriteString("Common_Shield")                        // 6: CommonVisualId
	w.WriteUint32(42)                                     // 7: CommonVisualHash
	w.WriteInt32(7)                                       // 8: PriorityWhenSameFrame
	w.WriteBool(false)                                    // 9: CanApplyTSAInteractingCharacter
	w.WriteBool(true)                                     // 10: CanApplyNotAliveTarget
	// DamagedLimitEffectDAO (7 fields)
	w.WriteInt64(limitAmount)                             // 11: LimitAmount
	w.WriteInt64(5000)                                    // 12: LimitHPRate
	w.WriteInt32(int32(battle.ExtraStatType_TargetMaxHP)) // 13: ExtraStatType (4)
	w.WriteInt32(int32(flatdata.EndConditionHitCount))    // 14: EndCondition (4)
	w.WriteString("10")                                   // 15: EndConditionArgumentFirst
	w.WriteNullCollectionHeader()                         // 16: EndConditionArgumentSecond
	w.WriteBool(true)                                     // 17: Dispellable
	return append([]byte(nil), w.GetBytes()...)
}

func buildManualSkillWire(t *testing.T) []byte {
	t.Helper()
	w := memorypack.NewWriter(64)
	w.WriteUnionHeader(0) // ManualSkillDAO
	mustWriteObjectHeader(t, w, 4)
	w.WriteString("ManualBuff")                            // 0: Name
	w.WriteString("SK_ManualBuff")                         // 1: SkillDataKey
	w.WriteCollectionHeader(0)                             // 2: Abilities
	w.WriteInt32(int32(battle.ManualSkillTypes_EventBuff)) // 3: ManualSkillType (3)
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
	if effect.Category != flatdata.LogicEffectCategoryBuff {
		t.Errorf("Category = %d, want %d", effect.Category, flatdata.LogicEffectCategoryBuff)
	}
	if effect.LimitAmount != 1 || effect.LimitHPRate != 5000 {
		t.Errorf("LimitAmount=%d LimitHPRate=%d, want 1 and 5000", effect.LimitAmount, effect.LimitHPRate)
	}
	if effect.ExtraStatType != battle.ExtraStatType_TargetMaxHP {
		t.Errorf("ExtraStatType = %d, want %d", effect.ExtraStatType, battle.ExtraStatType_TargetMaxHP)
	}
	if effect.EndCondition != flatdata.EndConditionHitCount {
		t.Errorf("EndCondition = %d, want %d", effect.EndCondition, flatdata.EndConditionHitCount)
	}
	if effect.EndConditionArgumentSecond != nil || !effect.Dispellable {
		t.Errorf("EndConditionArgumentSecond=%v Dispellable=%v, want nil and true", effect.EndConditionArgumentSecond, effect.Dispellable)
	}

	doc := marshalJSONMap(t, decoded)
	if doc["$type"] != "DamagedLimitEffectDAO" {
		t.Errorf("$type = %v, want %q", doc["$type"], "DamagedLimitEffectDAO")
	}
	assertJSONNumber(t, doc, "Category", int64(flatdata.LogicEffectCategoryBuff))
	assertJSONNumber(t, doc, "ExtraStatType", int64(battle.ExtraStatType_TargetMaxHP))
	assertJSONNumber(t, doc, "EndCondition", int64(flatdata.EndConditionHitCount))
	assertJSONNumber(t, doc, "LimitAmount", 1)
}

func TestDecodeSkillLogicRepresentative(t *testing.T) {
	t.Parallel()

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
	if skill.ManualSkillType != battle.ManualSkillTypes_EventBuff {
		t.Errorf("ManualSkillType = %d, want %d", skill.ManualSkillType, battle.ManualSkillTypes_EventBuff)
	}

	doc := marshalJSONMap(t, decoded)
	if doc["$type"] != "ManualSkillDAO" {
		t.Errorf("$type = %v, want %q", doc["$type"], "ManualSkillDAO")
	}
	assertJSONNumber(t, doc, "ManualSkillType", int64(battle.ManualSkillTypes_EventBuff))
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
