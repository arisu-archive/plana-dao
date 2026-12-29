package stage_test

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	memorypack "github.com/arisu-archive/memorypack-go/v2"

	"github.com/arisu-archive/plana-dao/stage"
)

// Independent union tags and numeric enum IDs verified from JP 1.76.490871 DiffableCs and wire-order.json.
const (
	jpGroundCommandTagActivateMovingArea   uint16 = 2  // MX/Logic/Battles/GroundCommand.cs: GroundCommandActivateMovingArea = 2
	jpGroundCommandTagWave                 uint16 = 58 // MX/Logic/Battles/GroundCommand.cs: GroundCommandWave = 58
	jpGroundCommandTagSetLimitBreakGauge   uint16 = 70 // MX/Logic/Battles/GroundCommand.cs: GroundCommandSetLimitBreakGauge = 70
	jpSpawnPointTagSpawnPoint              uint16 = 0  // MX/Logic/BattleEntities/SpawnPointBase.cs: SpawnPoint = 0
	jpUnknownUnionTag                      uint16 = 249
	jpAllClearConditionAllSpawnedEnemyDied int32  = 1 // MX/Logic/Battles/AllClearCondition.cs: AllSpawnedEnemyDied = 1
	jpGroundEventOperatorTypeOR            int32  = 1 // MX/Logic/Battles/GroundEventOperatorType.cs: OR = 1
	jpShapeTypeOBB                         int32  = 7 // MX/Core/Physics2D/Shapes/ShapeType.cs: OBB = 7
	jpEntityUniqueID                       int32  = 0x11223344
)

type shapeListMode int

const (
	shapeListNull shapeListMode = iota
	shapeListEmpty
	shapeListOneElement
)

type movingAreaTestOpts struct {
	height         float32
	shapeListMode  shapeListMode
	entityUniqueID int32
	active         bool
}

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

func writeVector2(w *memorypack.Writer, x, y float32) {
	w.WriteFloat32(x)
	w.WriteFloat32(y)
}

func writeVector3(w *memorypack.Writer, x, y, z float32) {
	w.WriteFloat32(x)
	w.WriteFloat32(y)
	w.WriteFloat32(z)
}

func buildShapeSpecificationRaw(t *testing.T) []byte {
	t.Helper()
	w := memorypack.NewWriter(48)
	w.WriteInt32(jpShapeTypeOBB) // 0: Type (offset 0..3)
	writeVector2(w, 1.25, -2.5)  // 1: PositionOffset (offset 4..11)
	w.WriteInt32(45)             // 2: AngleOffset (offset 12..15)
	w.WriteFloat32(3.5)          // 3: CircleRadius (offset 16..19)
	w.WriteFloat32(6.0)          // 4: DonutOuterRadius (offset 20..23)
	w.WriteFloat32(2.0)          // 5: DonutInnerRadius (offset 24..27)
	w.WriteInt32(90)             // 6: DonutAngle (offset 28..31)
	w.WriteFloat32(4.25)         // 7: FanRadius (offset 32..35)
	w.WriteInt32(60)             // 8: FanAngle (offset 36..39)
	w.WriteFloat32(8.75)         // 9: OBBWidth (offset 40..43)
	w.WriteFloat32(12.5)         // 10: OBBHeight (offset 44..47)
	raw := append([]byte(nil), w.GetBytes()...)
	if len(raw) != 48 {
		t.Fatalf("ShapeSpecification raw size = %d, want 48", len(raw))
	}
	return raw
}

func buildSpawnPointUnionWire(t *testing.T, entityUniqueID int32, active bool) []byte {
	t.Helper()
	w := memorypack.NewWriter(160)
	w.WriteUnionHeader(jpSpawnPointTagSpawnPoint) // tag 0: SpawnPoint
	mustWriteObjectHeader(t, w, 14)
	w.WriteInt32(entityUniqueID)   // 0: EntityId (4-byte unmanaged raw int32)
	w.WriteBool(active)            // 1: Active
	w.WriteCollectionHeader(1)     // 2: ConditionIdList
	w.WriteString("Cond_Spawn")    //    element 0
	w.WriteNullCollectionHeader()  // 3: CommandIdList
	w.WriteInt32(12)               // 4: TileX
	w.WriteInt32(34)               // 5: TileY
	w.WriteFloat32(1.5)            // 6: PositionHeight
	writeVector2(w, 3.25, -4.5)    // 7: Position (8-byte unmanaged)
	writeVector2(w, 0.0, 1.0)      // 8: Direction (8-byte unmanaged)
	w.WriteUint16(7)               // 9: SpawnAIGroupId
	w.WriteNullCollectionHeader()  // 10: SpawnConditionIdList
	w.WriteNullCollectionHeader()  // 11: SpawnCommandIdList
	w.WriteCollectionHeader(0)     // 12: MovePoints
	mustWriteObjectHeader(t, w, 5) // 13: SpawnData
	w.WriteString("Enemy_Boss_01") //   0: SpawnTemplateId
	w.WriteInt64(20001)            //   1: CostumeId
	w.WriteInt32(404)              //   2: AIId
	w.WriteBool(true)              //   3: AppearAction
	mustWriteObjectHeader(t, w, 4) //   4: SkillLevel
	w.WriteCollectionHeader(1)     //     0: ExSkill
	w.WriteInt32(5)                //       level 5
	w.WriteCollectionHeader(0)     //     1: PublicSkill
	w.WriteNullCollectionHeader()  //     2: PassiveSkill
	w.WriteNullCollectionHeader()  //     3: ExtraPassiveSkill
	return append([]byte(nil), w.GetBytes()...)
}

func buildSetLimitBreakGaugeUnionWire(t *testing.T, uiPath, prefabPath string) []byte {
	t.Helper()
	w := memorypack.NewWriter(160)
	w.WriteUnionHeader(jpGroundCommandTagSetLimitBreakGauge) // tag 70
	mustWriteObjectHeader(t, w, 15)
	w.WriteString("Cmd_LimitBreak") // 0: CommandID
	w.WriteBool(true)               // 1: WaitExecuteEnd
	w.WriteString(uiPath)           // 2: UIPath (precedes PrefabPath)
	w.WriteString(prefabPath)       // 3: PrefabPath
	w.WriteBool(true)               // 4: NotUseDefaultSkillSlotUI
	w.WriteInt64(30000)             // 5: MaxGauge
	w.WriteInt64(5000)              // 6: DefaultGauge
	w.WriteNullCollectionHeader()   // 7: GainRules
	w.WriteInt64(10001)             // 8: CharacterId
	w.WriteInt32(90)                // 9: CharacterLevel
	w.WriteInt32(5)                 // 10: CharacterGrade
	w.WriteCollectionHeader(0)      // 11: LimitBreakSkills
	w.WriteNullCollectionHeader()   // 12: LockRules
	w.WriteNullCollectionHeader()   // 13: AdditionalUIDataParameters
	w.WriteCollectionHeader(0)      // 14: AdditionalUIDecoParameters
	return append([]byte(nil), w.GetBytes()...)
}

func buildWaveUnionWire(t *testing.T, isClearLastWave bool, totalCount int32) []byte {
	t.Helper()
	w := memorypack.NewWriter(96)
	w.WriteUnionHeader(jpGroundCommandTagWave) // tag 58
	mustWriteObjectHeader(t, w, 7)
	w.WriteString("Cmd_Wave")                            // 0: CommandID
	w.WriteBool(false)                                   // 1: WaitExecuteEnd
	w.WriteString("Wave_01")                             // 2: UniqueId
	w.WriteInt32(jpAllClearConditionAllSpawnedEnemyDied) // 3: ClearCondition (1 = AllSpawnedEnemyDied)
	w.WriteCollectionHeader(0)                           // 4: Waves
	w.WriteBool(isClearLastWave)                         // 5: IsClearLastWave (precedes TotalCount)
	w.WriteInt32(totalCount)                             // 6: TotalCount
	return append([]byte(nil), w.GetBytes()...)
}

func writeMovingAreaObject(t *testing.T, w *memorypack.Writer, opts movingAreaTestOpts) {
	t.Helper()
	mustWriteObjectHeader(t, w, 21)
	switch opts.shapeListMode {
	case shapeListNull:
		w.WriteNullCollectionHeader() // 0: WalkableMovingAreaList (nil)
	case shapeListEmpty:
		w.WriteCollectionHeader(0) // 0: WalkableMovingAreaList (empty)
	case shapeListOneElement:
		w.WriteCollectionHeader(1) // 0: WalkableMovingAreaList (1 element -> must fail)
		mustWriteObjectHeader(t, w, 0)
	default:
		t.Fatalf("unexpected shapeListMode: %d", opts.shapeListMode)
	}
	w.WriteNullCollectionHeader() // 1: PreviousWalkableMovingAreaList
	w.WriteCollectionHeader(1)    // 2: ConnectedSpawnPointList
	w.WriteRaw(buildSpawnPointUnionWire(t, opts.entityUniqueID, opts.active))
	w.WriteNullCollectionHeader() // 3: AddedNodePerFrameXList
	w.WriteNullCollectionHeader() // 4: AddedNodePerFrameYList
	w.WriteNullCollectionHeader() // 5: RemovedNodePerFrameXList
	w.WriteNullCollectionHeader() // 6: RemovedNodePerFrameYList
	w.WriteNullCollectionHeader() // 7: HeightChangedNodePerFrameXList
	w.WriteNullCollectionHeader() // 8: HeightChangedNodePerFrameYList
	writeVector2(w, 1.0, 2.0)     // 9: Position2D
	writeVector2(w, 0.0, 1.0)     // 10: Direction2D
	w.WriteFloat32(3.5)           // 11: Height
	w.WriteFloat32(3.0)           // 12: PreviousHeight
	writeVector2(w, 0.5, 1.5)     // 13: InitialPosition2D
	writeVector2(w, 1.0, 0.0)     // 14: InitialDirection2D
	w.WriteFloat32(2.5)           // 15: InitialHeight
	w.WriteBool(true)             // 16: ApplyCumulativeHeight
	w.WriteBool(false)            // 17: RestoreHeightWhenOutOfArea
	w.WriteBool(true)             // 18: MoveAirUnit
	w.WriteBool(false)            // 19: MoveCameraRail
	w.WriteBool(true)             // 20: KeepCameraRailPointDirectionUnchanged
}

func buildActivateMovingAreaUnionWire(t *testing.T, opts movingAreaTestOpts) []byte {
	t.Helper()
	w := memorypack.NewWriter(384)
	w.WriteUnionHeader(jpGroundCommandTagActivateMovingArea) // tag 2
	mustWriteObjectHeader(t, w, 23)
	w.WriteString("Cmd_MovingArea")           // 0: CommandID
	w.WriteBool(true)                         // 1: WaitExecuteEnd
	w.WriteString("RootMotion_Platform")      // 2: PropRootMotionName
	w.WriteString("Anim_MoveForward")         // 3: AnimationName
	w.WriteInt32(2)                           // 4: RepeatCount
	writeVector2(w, 10.0, -5.0)               // 5: Center
	writeVector2(w, 0.0, 1.0)                 // 6: Direction
	w.WriteFloat32(opts.height)               // 7: Height
	w.WriteCollectionHeader(1)                // 8: WalkableMovingAreaSpecList
	w.WriteRaw(buildShapeSpecificationRaw(t)) //    48-byte unmanaged ShapeSpecification
	w.WriteCollectionHeader(1)                // 9: ConnectedSpawnPointBaseCommandIdList
	w.WriteString("SpawnCmd_01")              //    element 0
	w.WriteBool(true)                         // 10: ApplyCumulativeHeight
	w.WriteBool(false)                        // 11: RestoreHeightWhenOutOfArea
	w.WriteBool(true)                         // 12: MoveAirUnit
	w.WriteBool(false)                        // 13: MoveCameraRail
	w.WriteBool(true)                         // 14: KeepCameraRailPointDirectionUnchanged
	w.WriteNullCollectionHeader()             // 15: AddedNodePerFrameXList
	w.WriteNullCollectionHeader()             // 16: AddedNodePerFrameYList
	w.WriteNullCollectionHeader()             // 17: RemovedNodePerFrameXList
	w.WriteNullCollectionHeader()             // 18: RemovedNodePerFrameYList
	w.WriteNullCollectionHeader()             // 19: HeightChangedNodePerFrameXList
	w.WriteNullCollectionHeader()             // 20: HeightChangedNodePerFrameYList
	w.WriteBool(true)                         // 21: DrawBattleGizmo
	writeMovingAreaObject(t, w, opts)         // 22: MovingArea
	return append([]byte(nil), w.GetBytes()...)
}

func buildStageSaveDataWire(t *testing.T, commandUnions ...[]byte) []byte {
	t.Helper()
	w := memorypack.NewWriter(512)
	mustWriteObjectHeader(t, w, 6)              // StageSaveData
	w.WriteString("1.76.490871")                // 0: Version
	mustWriteObjectHeader(t, w, 2)              // 1: Global (*GlobalSaveData)
	writeVector3(w, 1.0, 2.0, 3.0)              //   0: Position (12-byte unmanaged Vector3)
	w.WriteCollectionHeader(1)                  //   1: Events
	mustWriteObjectHeader(t, w, 4)              //     GroundEvent
	w.WriteString("Event_Smoke")                //       0: EventName
	w.WriteInt32(jpGroundEventOperatorTypeOR)   // 1: Operator (1 = OR)
	w.WriteCollectionHeader(0)                  //       2: Conditions
	w.WriteCollectionHeader(len(commandUnions)) // 3: Commands
	for _, cmd := range commandUnions {
		w.WriteRaw(cmd)
	}
	w.WriteNullCollectionHeader() // 2: Sections
	w.WriteNullCollectionHeader() // 3: Formations
	w.WriteNullCollectionHeader() // 4: EnemyFormations
	w.WriteNullCollectionHeader() // 5: TemporaryCanUseSkillAreas
	return append([]byte(nil), w.GetBytes()...)
}

func fieldIndexByName(t *testing.T, typ reflect.Type, name string) int {
	t.Helper()
	for i := range typ.NumField() {
		if typ.Field(i).Name == name {
			return i
		}
	}
	t.Fatalf("%s missing field %q", typ, name)
	return -1
}

func assertLimitBreakGaugeCommand(t *testing.T, cmd *stage.GroundCommandSetLimitBreakGauge, wantUI, wantPrefab string) {
	t.Helper()
	if cmd.CommandID == nil || *cmd.CommandID != "Cmd_LimitBreak" || !cmd.WaitExecuteEnd {
		t.Errorf("base fields = (CommandID=%v, WaitExecuteEnd=%v), want (Cmd_LimitBreak, true)", cmd.CommandID, cmd.WaitExecuteEnd)
	}
	if cmd.UIPath == nil || *cmd.UIPath != wantUI {
		t.Errorf("UIPath = %v, want %q", cmd.UIPath, wantUI)
	}
	if cmd.PrefabPath == nil || *cmd.PrefabPath != wantPrefab {
		t.Errorf("PrefabPath = %v, want %q", cmd.PrefabPath, wantPrefab)
	}
	if !cmd.NotUseDefaultSkillSlotUI || cmd.MaxGauge != 30000 || cmd.DefaultGauge != 5000 {
		t.Errorf("unexpected gauge fields: NotUse=%v Max=%d Default=%d", cmd.NotUseDefaultSkillSlotUI, cmd.MaxGauge, cmd.DefaultGauge)
	}
	if cmd.CharacterId != 10001 || cmd.CharacterLevel != 90 || cmd.CharacterGrade != 5 {
		t.Errorf("unexpected character fields: Id=%d Level=%d Grade=%d", cmd.CharacterId, cmd.CharacterLevel, cmd.CharacterGrade)
	}
	if cmd.AdditionalUIDataParameters != nil {
		t.Errorf("AdditionalUIDataParameters = %v, want nil", cmd.AdditionalUIDataParameters)
	}
	if cmd.AdditionalUIDecoParameters == nil || len(cmd.AdditionalUIDecoParameters) != 0 {
		t.Errorf("AdditionalUIDecoParameters = %v, want non-nil empty slice", cmd.AdditionalUIDecoParameters)
	}
}

func TestGroundCommandSetLimitBreakGaugeUIPathBeforePrefabPath(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeFor[stage.GroundCommandSetLimitBreakGauge]()
	uiIdx := fieldIndexByName(t, typ, "UIPath")
	prefabIdx := fieldIndexByName(t, typ, "PrefabPath")
	if uiIdx >= prefabIdx {
		t.Fatalf("UIPath field index (%d) >= PrefabPath field index (%d)", uiIdx, prefabIdx)
	}

	const (
		wantUIPath     = "UI/UIAssetObject/DistinctUIPath"
		wantPrefabPath = "Prefabs/Battle/DistinctPrefabPath"
	)

	cmdWire := buildSetLimitBreakGaugeUnionWire(t, wantUIPath, wantPrefabPath)

	t.Run("decode_stage_save_data", func(t *testing.T) {
		t.Parallel()
		data := buildStageSaveDataWire(t, cmdWire)
		decoded, err := stage.DecodeStageSaveData(data)
		if err != nil {
			t.Fatalf("DecodeStageSaveData: %v", err)
		}
		if decoded == nil || decoded.Global == nil || len(decoded.Global.Events) != 1 || len(decoded.Global.Events[0].Commands) != 1 {
			t.Fatalf("unexpected StageSaveData structure: %+v", decoded)
		}
		cmd, ok := decoded.Global.Events[0].Commands[0].(*stage.GroundCommandSetLimitBreakGauge)
		if !ok {
			t.Fatalf("command type = %T, want *stage.GroundCommandSetLimitBreakGauge", decoded.Global.Events[0].Commands[0])
		}
		assertLimitBreakGaugeCommand(t, cmd, wantUIPath, wantPrefabPath)

		doc := marshalJSONMap(t, cmd)
		if doc["$type"] != "GroundCommandSetLimitBreakGauge" {
			t.Errorf("$type = %v, want %q", doc["$type"], "GroundCommandSetLimitBreakGauge")
		}
	})

	t.Run("direct_reader", func(t *testing.T) {
		t.Parallel()
		r := memorypack.NewReader(cmdWire)
		var rawCmd stage.GroundCommand
		if err := r.ReadValue(&rawCmd); err != nil {
			t.Fatalf("ReadValue(GroundCommand): %v", err)
		}
		if r.Remaining() != 0 {
			t.Fatalf("Remaining() = %d, want 0", r.Remaining())
		}
		cmd, ok := rawCmd.(*stage.GroundCommandSetLimitBreakGauge)
		if !ok {
			t.Fatalf("command type = %T, want *stage.GroundCommandSetLimitBreakGauge", rawCmd)
		}
		assertLimitBreakGaugeCommand(t, cmd, wantUIPath, wantPrefabPath)
	})
}

func assertWaveEvent(t *testing.T, event *stage.GroundEvent, wantClear bool, wantTotal int32) {
	t.Helper()
	if event.Operator != stage.GroundEventOperatorType_OR {
		t.Errorf("Operator = %d, want GroundEventOperatorType_OR (%d)", event.Operator, jpGroundEventOperatorTypeOR)
	}
	wave, ok := event.Commands[0].(*stage.GroundCommandWave)
	if !ok {
		t.Fatalf("command type = %T, want *stage.GroundCommandWave", event.Commands[0])
	}
	if wave.UniqueId == nil || *wave.UniqueId != "Wave_01" {
		t.Errorf("UniqueId = %v, want %q", wave.UniqueId, "Wave_01")
	}
	if wave.ClearCondition != stage.AllClearCondition_AllSpawnedEnemyDied {
		t.Errorf("ClearCondition = %d, want AllClearCondition_AllSpawnedEnemyDied (%d)", wave.ClearCondition, jpAllClearConditionAllSpawnedEnemyDied)
	}
	if wave.IsClearLastWave != wantClear || wave.TotalCount != wantTotal {
		t.Errorf("IsClearLastWave=%v TotalCount=%d, want %v and %d", wave.IsClearLastWave, wave.TotalCount, wantClear, wantTotal)
	}

	eventDoc := marshalJSONMap(t, event)
	assertJSONNumber(t, eventDoc, "Operator", int64(jpGroundEventOperatorTypeOR))

	waveDoc := marshalJSONMap(t, wave)
	if waveDoc["$type"] != "GroundCommandWave" {
		t.Errorf("$type = %v, want %q", waveDoc["$type"], "GroundCommandWave")
	}
	assertJSONNumber(t, waveDoc, "ClearCondition", int64(jpAllClearConditionAllSpawnedEnemyDied))
	assertJSONNumber(t, waveDoc, "TotalCount", int64(wantTotal))
}

func TestGroundCommandWaveOrderAndNumericEnumJSON(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeFor[stage.GroundCommandWave]()
	isClearIdx := fieldIndexByName(t, typ, "IsClearLastWave")
	totalCountIdx := fieldIndexByName(t, typ, "TotalCount")
	if isClearIdx >= totalCountIdx {
		t.Fatalf("IsClearLastWave field index (%d) >= TotalCount field index (%d)", isClearIdx, totalCountIdx)
	}
	if int32(stage.AllClearCondition_AllSpawnedEnemyDied) != jpAllClearConditionAllSpawnedEnemyDied {
		t.Errorf("AllClearCondition_AllSpawnedEnemyDied = %d, want %d", stage.AllClearCondition_AllSpawnedEnemyDied, jpAllClearConditionAllSpawnedEnemyDied)
	}
	if int32(stage.GroundEventOperatorType_OR) != jpGroundEventOperatorTypeOR {
		t.Errorf("GroundEventOperatorType_OR = %d, want %d", stage.GroundEventOperatorType_OR, jpGroundEventOperatorTypeOR)
	}
	if int32(stage.ShapeType_OBB) != jpShapeTypeOBB {
		t.Errorf("ShapeType_OBB = %d, want %d", stage.ShapeType_OBB, jpShapeTypeOBB)
	}

	cases := []struct {
		name            string
		isClearLastWave bool
		totalCount      int32
	}{
		{name: "clear_true_count_513", isClearLastWave: true, totalCount: 513},
		{name: "clear_false_count_770", isClearLastWave: false, totalCount: 770},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cmdWire := buildWaveUnionWire(t, tc.isClearLastWave, tc.totalCount)
			decoded, err := stage.DecodeStageSaveData(buildStageSaveDataWire(t, cmdWire))
			if err != nil {
				t.Fatalf("DecodeStageSaveData: %v", err)
			}
			assertWaveEvent(t, decoded.Global.Events[0], tc.isClearLastWave, tc.totalCount)
		})
	}
}

func assertShapeSpecification(t *testing.T, spec stage.ShapeSpecification) {
	t.Helper()
	if spec.Type != stage.ShapeType_OBB {
		t.Errorf("ShapeSpecification.Type = %d, want ShapeType_OBB (%d)", spec.Type, jpShapeTypeOBB)
	}
	if spec.PositionOffset != (stage.Vector2{X: 1.25, Y: -2.5}) || spec.AngleOffset != 45 {
		t.Errorf("PositionOffset=%+v AngleOffset=%d, want {1.25,-2.5} and 45", spec.PositionOffset, spec.AngleOffset)
	}
	if spec.CircleRadius != 3.5 || spec.DonutOuterRadius != 6.0 || spec.DonutInnerRadius != 2.0 || spec.DonutAngle != 90 {
		t.Errorf("unexpected circle/donut fields: %+v", spec)
	}
	if spec.FanRadius != 4.25 || spec.FanAngle != 60 || spec.OBBWidth != 8.75 || spec.OBBHeight != 12.5 {
		t.Errorf("unexpected fan/OBB fields: %+v", spec)
	}

	specDoc := marshalJSONMap(t, spec)
	assertJSONNumber(t, specDoc, "Type", int64(jpShapeTypeOBB))
}

func assertSpawnPoint(t *testing.T, sp *stage.SpawnPoint, wantUniqueID int32, wantActive bool) {
	t.Helper()
	if sp.EntityId.UniqueId != wantUniqueID {
		t.Errorf("EntityId.UniqueId = %#x, want %#x", sp.EntityId.UniqueId, wantUniqueID)
	}
	if sp.Active != wantActive {
		t.Errorf("Active = %v, want %v", sp.Active, wantActive)
	}
	if len(sp.ConditionIdList) != 1 || sp.ConditionIdList[0] == nil || *sp.ConditionIdList[0] != "Cond_Spawn" {
		t.Errorf("ConditionIdList = %v, want [Cond_Spawn]", sp.ConditionIdList)
	}
	if sp.TileX != 12 || sp.TileY != 34 || sp.PositionHeight != 1.5 {
		t.Errorf("Tile=(%d,%d) PositionHeight=%v, want (12,34) and 1.5", sp.TileX, sp.TileY, sp.PositionHeight)
	}
	if sp.Position != (stage.Vector2{X: 3.25, Y: -4.5}) || sp.Direction != (stage.Vector2{X: 0.0, Y: 1.0}) {
		t.Errorf("Position=%+v Direction=%+v", sp.Position, sp.Direction)
	}
	if sp.SpawnAIGroupId != 7 {
		t.Errorf("SpawnAIGroupId = %d, want 7", sp.SpawnAIGroupId)
	}
	if sp.SpawnData.SpawnTemplateId == nil || *sp.SpawnData.SpawnTemplateId != "Enemy_Boss_01" {
		t.Errorf("SpawnTemplateId = %v, want Enemy_Boss_01", sp.SpawnData.SpawnTemplateId)
	}
	if sp.SpawnData.CostumeId != 20001 || sp.SpawnData.AIId != 404 || !sp.SpawnData.AppearAction {
		t.Errorf("unexpected SpawnData: %+v", sp.SpawnData)
	}
	if len(sp.SpawnData.SkillLevel.ExSkill) != 1 || sp.SpawnData.SkillLevel.ExSkill[0] != 5 {
		t.Errorf("ExSkill = %v, want [5]", sp.SpawnData.SkillLevel.ExSkill)
	}

	spDoc := marshalJSONMap(t, sp)
	if spDoc["$type"] != "SpawnPoint" {
		t.Errorf("$type = %v, want %q", spDoc["$type"], "SpawnPoint")
	}
}

func assertActivateMovingAreaCommand(t *testing.T, cmd *stage.GroundCommandActivateMovingArea) {
	t.Helper()
	if len(cmd.WalkableMovingAreaSpecList) != 1 {
		t.Fatalf("len(WalkableMovingAreaSpecList) = %d, want 1", len(cmd.WalkableMovingAreaSpecList))
	}
	assertShapeSpecification(t, cmd.WalkableMovingAreaSpecList[0])

	// Verify fields following the 48-byte unmanaged ShapeSpecification stay aligned.
	if len(cmd.ConnectedSpawnPointBaseCommandIdList) != 1 || cmd.ConnectedSpawnPointBaseCommandIdList[0] == nil || *cmd.ConnectedSpawnPointBaseCommandIdList[0] != "SpawnCmd_01" {
		t.Errorf("ConnectedSpawnPointBaseCommandIdList = %v, want [SpawnCmd_01]", cmd.ConnectedSpawnPointBaseCommandIdList)
	}
	if !cmd.ApplyCumulativeHeight || cmd.RestoreHeightWhenOutOfArea || !cmd.MoveAirUnit || cmd.MoveCameraRail || !cmd.KeepCameraRailPointDirectionUnchanged || !cmd.DrawBattleGizmo {
		t.Errorf("misaligned trailing bools on GroundCommandActivateMovingArea: %+v", cmd)
	}
	if cmd.MovingArea == nil || len(cmd.MovingArea.ConnectedSpawnPointList) != 1 {
		t.Fatalf("unexpected MovingArea: %+v", cmd.MovingArea)
	}
	sp, ok := cmd.MovingArea.ConnectedSpawnPointList[0].(*stage.SpawnPoint)
	if !ok {
		t.Fatalf("ConnectedSpawnPointList[0] type = %T, want *stage.SpawnPoint", cmd.MovingArea.ConnectedSpawnPointList[0])
	}
	assertSpawnPoint(t, sp, jpEntityUniqueID, true)
}

func TestGroundCommandActivateMovingAreaUnmanagedAndSpawnPoint(t *testing.T) {
	t.Parallel()

	t.Run("direct_unmanaged_shape_specification", func(t *testing.T) {
		t.Parallel()
		r := memorypack.NewReader(buildShapeSpecificationRaw(t))
		var spec stage.ShapeSpecification
		if err := r.ReadValue(&spec); err != nil {
			t.Fatalf("ReadValue(ShapeSpecification): %v", err)
		}
		if r.Remaining() != 0 {
			t.Fatalf("Remaining() = %d, want 0", r.Remaining())
		}
		assertShapeSpecification(t, spec)
	})

	t.Run("direct_unmanaged_entity_id", func(t *testing.T) {
		t.Parallel()
		w := memorypack.NewWriter(4)
		w.WriteInt32(jpEntityUniqueID)
		raw := w.GetBytes()
		if len(raw) != 4 {
			t.Fatalf("EntityId raw size = %d, want 4", len(raw))
		}
		r := memorypack.NewReader(raw)
		var id stage.EntityId
		if err := r.ReadValue(&id); err != nil {
			t.Fatalf("ReadValue(EntityId): %v", err)
		}
		if r.Remaining() != 0 || id.UniqueId != jpEntityUniqueID {
			t.Fatalf("decoded=%#x remaining=%d, want %#x and 0", id.UniqueId, r.Remaining(), jpEntityUniqueID)
		}
	})

	t.Run("decode_stage_save_data_with_moving_area", func(t *testing.T) {
		t.Parallel()
		cmdWire := buildActivateMovingAreaUnionWire(t, movingAreaTestOpts{
			height:         4.5,
			shapeListMode:  shapeListNull,
			entityUniqueID: jpEntityUniqueID,
			active:         true,
		})
		decoded, err := stage.DecodeStageSaveData(buildStageSaveDataWire(t, cmdWire))
		if err != nil {
			t.Fatalf("DecodeStageSaveData: %v", err)
		}
		cmd, ok := decoded.Global.Events[0].Commands[0].(*stage.GroundCommandActivateMovingArea)
		if !ok {
			t.Fatalf("command type = %T, want *stage.GroundCommandActivateMovingArea", decoded.Global.Events[0].Commands[0])
		}
		assertActivateMovingAreaCommand(t, cmd)
	})
}

func TestMovingAreaWalkableShapeListSemantics(t *testing.T) {
	t.Parallel()

	t.Run("null_list_decodes_to_nil", func(t *testing.T) {
		t.Parallel()
		cmdWire := buildActivateMovingAreaUnionWire(t, movingAreaTestOpts{
			height:         2.0,
			shapeListMode:  shapeListNull,
			entityUniqueID: jpEntityUniqueID,
			active:         true,
		})
		decoded, err := stage.DecodeStageSaveData(buildStageSaveDataWire(t, cmdWire))
		if err != nil {
			t.Fatalf("DecodeStageSaveData(null shape list): %v", err)
		}
		cmd, ok := decoded.Global.Events[0].Commands[0].(*stage.GroundCommandActivateMovingArea)
		if !ok || cmd.MovingArea == nil {
			t.Fatalf("unexpected command: %+v", decoded.Global.Events[0].Commands[0])
		}
		if cmd.MovingArea.WalkableMovingAreaList != nil {
			t.Errorf("WalkableMovingAreaList = %#v, want nil", cmd.MovingArea.WalkableMovingAreaList)
		}
	})

	t.Run("empty_list_decodes_to_non_nil_empty_slice", func(t *testing.T) {
		t.Parallel()
		cmdWire := buildActivateMovingAreaUnionWire(t, movingAreaTestOpts{
			height:         2.0,
			shapeListMode:  shapeListEmpty,
			entityUniqueID: jpEntityUniqueID,
			active:         true,
		})
		decoded, err := stage.DecodeStageSaveData(buildStageSaveDataWire(t, cmdWire))
		if err != nil {
			t.Fatalf("DecodeStageSaveData(empty shape list): %v", err)
		}
		cmd, ok := decoded.Global.Events[0].Commands[0].(*stage.GroundCommandActivateMovingArea)
		if !ok || cmd.MovingArea == nil {
			t.Fatalf("unexpected command: %+v", decoded.Global.Events[0].Commands[0])
		}
		if cmd.MovingArea.WalkableMovingAreaList == nil || len(cmd.MovingArea.WalkableMovingAreaList) != 0 {
			t.Errorf("WalkableMovingAreaList = %#v, want non-nil empty slice", cmd.MovingArea.WalkableMovingAreaList)
		}
	})

	t.Run("non_empty_list_returns_error", func(t *testing.T) {
		t.Parallel()
		cmdWire := buildActivateMovingAreaUnionWire(t, movingAreaTestOpts{
			height:         2.0,
			shapeListMode:  shapeListOneElement,
			entityUniqueID: jpEntityUniqueID,
			active:         true,
		})
		if _, err := stage.DecodeStageSaveData(buildStageSaveDataWire(t, cmdWire)); err == nil {
			t.Fatal("DecodeStageSaveData(non-empty []stage.Shape) succeeded, want error")
		}
	})
}

func buildStageWithMovingAreaHeight(t *testing.T, height float32) []byte {
	t.Helper()
	cmd := buildActivateMovingAreaUnionWire(t, movingAreaTestOpts{
		height:         height,
		shapeListMode:  shapeListEmpty,
		entityUniqueID: jpEntityUniqueID,
		active:         true,
	})
	return buildStageSaveDataWire(t, cmd)
}

func buildUnknownCommandUnionWire(t *testing.T) []byte {
	t.Helper()
	w := memorypack.NewWriter(4)
	w.WriteUnionHeader(jpUnknownUnionTag)
	mustWriteObjectHeader(t, w, 0)
	return append([]byte(nil), w.GetBytes()...)
}

func TestDecodeStageSaveDataControlNullAndMalformedInputs(t *testing.T) {
	t.Parallel()

	validPayload := buildStageWithMovingAreaHeight(t, 2.5)

	t.Run("valid_control", func(t *testing.T) {
		t.Parallel()
		decoded, err := stage.DecodeStageSaveData(validPayload)
		if err != nil {
			t.Fatalf("DecodeStageSaveData(valid): %v", err)
		}
		if decoded == nil || decoded.Version == nil || *decoded.Version != "1.76.490871" {
			t.Fatalf("unexpected valid StageSaveData: %+v", decoded)
		}
	})

	t.Run("memorypack_null_returns_nil", func(t *testing.T) {
		t.Parallel()
		decoded, err := stage.DecodeStageSaveData([]byte{0xff})
		if err != nil {
			t.Fatalf("DecodeStageSaveData(0xff): %v", err)
		}
		if decoded != nil {
			t.Fatalf("DecodeStageSaveData(0xff) = %+v, want nil", decoded)
		}
	})

	malformed := []struct {
		name string
		data []byte
	}{
		{name: "empty_nil", data: nil},
		{name: "empty_slice", data: []byte{}},
		{name: "truncated", data: validPayload[:8]},
		{name: "unknown_union_tag", data: buildStageSaveDataWire(t, buildUnknownCommandUnionWire(t))},
		{name: "trailing_bytes", data: append(append([]byte(nil), validPayload...), 0x00)},
		{name: "nan_float", data: buildStageWithMovingAreaHeight(t, float32(math.NaN()))},
		{name: "pos_inf_float", data: buildStageWithMovingAreaHeight(t, float32(math.Inf(1)))},
		{name: "neg_inf_float", data: buildStageWithMovingAreaHeight(t, float32(math.Inf(-1)))},
	}

	for _, tc := range malformed {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := stage.DecodeStageSaveData(tc.data); err == nil {
				t.Fatalf("DecodeStageSaveData(%s) succeeded, want error", tc.name)
			}
		})
	}
}
