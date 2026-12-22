package schema

import (
	"context"
	"fmt"

	"github.com/arena-ml/terraform-provider-arenaml/generator/client"
	"github.com/arena-ml/terraform-provider-arenaml/helper"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type SensorProfileModel struct {
	SensorCommon
	ModelCommon
}

type SensorModel struct {
	ModelCommon
	SensorCommon
	ProfileID types.String `tfsdk:"profile_id"` // id of sensor profile
	Inactive  types.Bool   `tfsdk:"inactive"`
}

type SensorCommon struct {
	Kind      types.String     `tfsdk:"kind"`
	Model     types.String     `tfsdk:"model"`
	Spec      *SensorSpec      `tfsdk:"spec"`
	Interface *SensorInterface `tfsdk:"interface"`
}

type SensorSpec struct {
	Comm        types.Map            `tfsdk:"comm"`
	HFov        types.Float32        `tfsdk:"h_fov"`
	MaxRange    types.Float32        `tfsdk:"max_range"`
	MaxRateInHz types.Float32        `tfsdk:"max_rate_in_hz"`
	Media       types.Map            `tfsdk:"media"`
	MinRange    types.Float32        `tfsdk:"min_range"`
	MinRateInHz types.Float32        `tfsdk:"min_rate_in_hz"`
	Misc        jsontypes.Normalized `tfsdk:"misc"`
	Origin      types.Map            `tfsdk:"origin"`
	Operating   types.Map            `tfsdk:"operating"`
	Power       types.Map            `tfsdk:"power"`
	RangeUnit   types.String         `tfsdk:"range_unit"`
	VFoV        types.Float32        `tfsdk:"v_fov"`
}

type SensorInterface struct {
	Cable    types.Map    `tfsdk:"cable"`
	DeviceIo types.Map    `tfsdk:"device_io"`
	Kind     types.String `tfsdk:"kind"`
	SensorIo types.Map    `tfsdk:"sensor_io"`
}

func (s *SensorProfileModel) FillFromResp(ctx context.Context, r client.EntSensorProfile) (err error) {
	helper.ConvertJSONStructToSimpleTF(ctx, r, s)

	mc := &ModelCommon{}
	helper.ConvertJSONStructToSimpleTF(ctx, r, mc)
	s.ModelCommon = *mc
	tflog.Warn(ctx, fmt.Sprintf("model common for sensor profile \n\n %+v \n\n %+v \n\n", mc, r))

	sc := &SensorCommon{}
	helper.ConvertJSONStructToSimpleTF(ctx, r, sc)
	err = sc.FillSpecAndInterface(ctx, r.Kind, r.Spec, r.Interface)
	if err != nil {
		return
	}
	s.SensorCommon = *sc

	return
}

func (s *SensorProfileModel) ToModelJSON(ctx context.Context) (jsonProfile client.EntSensorProfile, err error) {
	err = helper.ConvertTfModelToApiJSON(ctx, *s, &jsonProfile)
	if err != nil {
		return
	}

	err = helper.ConvertTfModelToApiJSON(ctx, s.ModelCommon, &jsonProfile)
	if err != nil {
		return
	}

	err = helper.ConvertTfModelToApiJSON(ctx, s.SensorCommon, &jsonProfile)
	if err != nil {
		return
	}

	if s.Spec != nil {
		spec, sErr := s.Spec.ToModelJSON(ctx)
		if sErr != nil {
			err = sErr
			return
		}
		jsonProfile.Spec = &spec
	}

	if s.Interface != nil {
		ifc, iErr := s.Interface.ToModelJSON(ctx)
		if iErr != nil {
			err = iErr
			return
		}
		jsonProfile.Interface = &ifc
	}

	return
}

func (sm *SensorModel) FillFromResp(ctx context.Context, r client.EntSensor) (err error) {
	helper.ConvertJSONStructToSimpleTF(ctx, r, sm)

	mc := &ModelCommon{}
	helper.ConvertJSONStructToSimpleTF(ctx, r, mc)
	sm.ModelCommon = *mc

	sc := &SensorCommon{}
	helper.ConvertJSONStructToSimpleTF(ctx, r, sc)
	err = sc.FillSpecAndInterface(ctx, r.Kind, r.Spec, r.Interface)
	if err != nil {
		return
	}
	sm.SensorCommon = *sc

	if r.Inactive != nil {
		sm.Inactive = types.BoolValue(*r.Inactive)
	}

	if r.Edges != nil && r.Edges.Profile != nil && r.Edges.Profile.Id != nil {
		id := r.Edges.Profile.Id
		sm.ProfileID = types.StringValue(*id)
	}

	return
}

func (sm *SensorModel) ToModelJSON(ctx context.Context) (jsonSensor client.EntSensor, err error) {
	err = helper.ConvertTfModelToApiJSON(ctx, sm, &jsonSensor)
	if err != nil {
		return
	}

	err = helper.ConvertTfModelToApiJSON(ctx, sm.ModelCommon, &jsonSensor)
	if err != nil {
		return
	}

	err = helper.ConvertTfModelToApiJSON(ctx, sm.SensorCommon, &jsonSensor)
	if err != nil {
		return
	}

	if sm.Spec != nil {
		spec, sErr := sm.Spec.ToModelJSON(ctx)
		if sErr != nil {
			err = sErr
			return
		}
		jsonSensor.Spec = &spec
	}

	if sm.Interface != nil {
		ifc, iErr := sm.Interface.ToModelJSON(ctx)
		if iErr != nil {
			err = iErr
			return
		}
		jsonSensor.Interface = &ifc
	}

	if !sm.ProfileID.IsNull() && !sm.ProfileID.IsUnknown() {
		id := sm.ProfileID.ValueString()
		jsonSensor.Edges = &client.EntSensorEdges{
			Profile: &client.EntSensorProfile{Id: &id},
		}
	}

	return jsonSensor, validSensorJson(jsonSensor)
}

func validSensorJson(j client.EntSensor) error {
	modelEmpty := j.Model == nil || *j.Model == ""
	kindEmpty := j.Kind == nil || *j.Kind == ""
	profileEmpty := j.Edges == nil || j.Edges.Profile == nil || j.Edges.Profile.Id == nil || *j.Edges.Profile.Id == ""

	if modelEmpty && profileEmpty {
		return fmt.Errorf("both model and profile-id of a sensor resource can't be empty")
	}

	if kindEmpty && profileEmpty {
		return fmt.Errorf("both kind and profile-id of a sensor resource can't be empty")
	}

	return nil
}

func (sc *SensorCommon) FillSpecAndInterface(ctx context.Context, kind *string, rSpec *client.SchemaSensorSpec, ifc *client.SchemaSensorInterface) (err error) {

	// parse spec using its own method
	if rSpec != nil {
		spec := &SensorSpec{}
		err = spec.FillFromResp(ctx, *rSpec)
		if err != nil {
			return
		}
		sc.Spec = spec
	}

	if ifc != nil {
		interfaceSpec := &SensorInterface{}
		err = interfaceSpec.FillFromResp(ctx, *ifc)
		if err != nil {
			return
		}
		sc.Interface = interfaceSpec
	}

	return nil
}

func (s *SensorSpec) FillFromResp(ctx context.Context, resp client.SchemaSensorSpec) (err error) {
	// Handles scalar fields: HFov, MaxRange, MaxRateInHz, MinRange, MinRateInHz, RangeUnit, Units, VFoV
	helper.ConvertJSONStructToSimpleTF(ctx, resp, s)

	// map[string]string fields
	s.Comm, err = helper.ToTfStringMap(ctx, resp.Comm)
	if err != nil {
		return fmt.Errorf("comm: %w", err)
	}

	s.Media, err = helper.ToTfStringMap(ctx, resp.Media)
	if err != nil {
		return fmt.Errorf("media: %w", err)
	}

	s.Origin, err = helper.ToTfStringMap(ctx, resp.Origin)
	if err != nil {
		return fmt.Errorf("origin: %w", err)
	}

	// map[string]float32 fields — convert to float32 map for TF
	s.Operating, err = helper.TfMapFromGoMapFloat32(ctx, resp.Operating)
	if err != nil {
		return fmt.Errorf("operating: %w", err)
	}

	s.Power, err = helper.TfMapFromGoMapFloat32(ctx, resp.Power)
	if err != nil {
		return fmt.Errorf("operating: %w", err)
	}

	if resp.Misc != nil {
		s.Misc, err = helper.JSONObjToNormalized(*resp.Misc)
		if err != nil {
			return
		}
	} else {
		s.Misc = jsontypes.NewNormalizedNull()
	}

	return nil
}

func (s *SensorSpec) ToModelJSON(ctx context.Context) (spec client.SchemaSensorSpec, err error) {
	err = helper.ConvertTfModelToApiJSON(ctx, *s, &spec)

	// map[string]string fields
	if !s.Comm.IsNull() && !s.Comm.IsUnknown() {
		comm, ok := helper.TfMapStrToGoMap(ctx, s.Comm)
		if !ok {
			err = fmt.Errorf("failed to convert comm map")
			return
		}
		spec.Comm = &comm
	}

	if !s.Media.IsNull() && !s.Media.IsUnknown() {
		media, ok := helper.TfMapStrToGoMap(ctx, s.Media)
		if !ok {
			err = fmt.Errorf("failed to convert comm map")
			return
		}
		spec.Media = &media
	}

	if !s.Origin.IsNull() && !s.Origin.IsUnknown() {
		origin, ok := helper.TfMapStrToGoMap(ctx, s.Origin)
		if !ok {
			err = fmt.Errorf("failed to convert comm map")
			return
		}
		spec.Origin = &origin
	}

	if !s.Operating.IsNull() && !s.Operating.IsUnknown() {
		operating, ok := helper.GoMapFloat32FromTfMap(ctx, s.Operating)
		if !ok {
			err = fmt.Errorf("failed to convert comm map")
			return
		}
		spec.Operating = &operating
	}

	if !s.Power.IsNull() && !s.Power.IsUnknown() {
		pw, ok := helper.GoMapFloat32FromTfMap(ctx, s.Power)
		if !ok {
			err = fmt.Errorf("failed to convert comm map")
			return
		}
		spec.Power = &pw
	}

	if !s.Misc.IsNull() && !s.Misc.IsUnknown() {
		misc, iErr := helper.TfJSONToGoMapInterface(ctx, s.Misc)
		err = iErr
		if err != nil {
			err = fmt.Errorf("failed to convert comm map")
			return
		}
		spec.Misc = &misc
	}

	return
}

func (s *SensorInterface) FillFromResp(ctx context.Context, resp client.SchemaSensorInterface) (err error) {
	// Handles scalar field: Kind
	helper.ConvertJSONStructToSimpleTF(ctx, resp, s)

	s.Cable, err = helper.ToTfStringMap(ctx, resp.Cable)
	if err != nil {
		return fmt.Errorf("cable: %w", err)
	}

	s.DeviceIo, err = helper.ToTfStringMap(ctx, resp.DeviceIo)
	if err != nil {
		return fmt.Errorf("device_io: %w", err)
	}

	s.SensorIo, err = helper.ToTfStringMap(ctx, resp.SensorIo)
	if err != nil {
		return fmt.Errorf("sensor_io: %w", err)
	}

	return nil
}

func sensorSpecAttrs() []BaseSchema {
	return []BaseSchema{
		{Name: "comm", AttrType: TfMap, SubType: TfString, Optional: true, Desc: "communication parameters"},
		{Name: "h_fov", AttrType: TFFloat, Optional: true, Desc: "horizontal field of view"},
		{Name: "max_range", AttrType: TFFloat, Optional: true, Desc: "maximum range"},
		{Name: "max_rate_in_hz", AttrType: TFFloat, Optional: true, Desc: "maximum rate in Hz"},
		{Name: "media", AttrType: TfMap, SubType: TfString, Optional: true, Desc: "media parameters"},
		{Name: "min_range", AttrType: TFFloat, Optional: true, Desc: "minimum range"},
		{Name: "min_rate_in_hz", AttrType: TFFloat, Optional: true, Desc: "minimum rate in Hz"},
		{Name: "misc", AttrType: TfJSON, Optional: true, Desc: "miscellaneous parameters"},
		{Name: "origin", AttrType: TfMap, SubType: TfString, Optional: true, Desc: "details such as vendor,importer, sku, country, year etc"},
		{Name: "operating", AttrType: TfMap, SubType: TFFloat, Optional: true, Desc: "operating parameters"},
		{Name: "power", AttrType: TfMap, SubType: TFFloat, Optional: true, Desc: "power parameters"},
		{Name: "range_unit", AttrType: TfString, Optional: true, Desc: "unit for range values"},
		{Name: "v_fov", AttrType: TFFloat, Optional: true, Desc: "vertical field of view"},
	}
}

func sensorInterfaceAttrs() []BaseSchema {
	return []BaseSchema{
		{Name: "cable", AttrType: TfMap, SubType: TfString, Optional: true, Desc: "cable interface parameters"},
		{Name: "device_io", AttrType: TfMap, SubType: TfString, Optional: true, Desc: "device IO parameters"},
		{Name: "kind", AttrType: TfString, Required: true, Desc: "interface kind"},
		{Name: "sensor_io", AttrType: TfMap, SubType: TfString, Optional: true, Desc: "sensor IO parameters"},
	}
}

func sensorAttrs() []BaseSchema {
	attrs := giveCommonAttributes()
	sensorSpecific := []BaseSchema{
		{Name: "model", AttrType: TfString, Optional: true, Desc: "sensor model, this needs to match the driver's supported model name/regex in the sensor-agent"},
		{Name: "kind", AttrType: TfString, Required: true, Desc: "sensor kind"},
		{Name: "profile_id", AttrType: TfString, Optional: true, Desc: "id of sensor profile"},
		{Name: "inactive", AttrType: TfBoolean, Optional: true, Desc: "whether the sensor is inactive"},
	}
	return append(attrs, sensorSpecific...)
}

func SensorProfileResourceSchema() rschema.Schema {
	attrs := ResAttributes(sensorProfileAttrs())
	attrs["spec"] = rschema.SingleNestedAttribute{
		Attributes:          ResAttributes(sensorSpecAttrs()),
		Required:            true,
		Description:         "Physical sensor characteristics (range, field-of-view, rates, power, communication, media and origin metadata) shared by all sensors derived from this profile.",
		MarkdownDescription: "Physical sensor characteristics (range, field-of-view, rates, power, communication, media and origin metadata) shared by all sensors derived from this profile.",
	}
	attrs["interface"] = rschema.SingleNestedAttribute{
		Attributes:          ResAttributes(sensorInterfaceAttrs()),
		Optional:            true,
		Description:         "Default interface description (cable, device IO, sensor IO and interface kind) for sensors derived from this profile.",
		MarkdownDescription: "Default interface description (cable, device IO, sensor IO and interface kind) for sensors derived from this profile.",
	}
	return rschema.Schema{
		Attributes:          attrs,
		Description:         "Manages a sensor profile: a reusable template describing the physical characteristics and interface of a class of sensors (e.g. a specific camera or LiDAR model). Sensors can reference a profile to inherit its `spec` and `interface` and avoid duplication.",
		MarkdownDescription: "Manages a sensor profile: a reusable template describing the physical characteristics and interface of a class of sensors (e.g. a specific camera or LiDAR model).\n\n`arena_sensor` resources can reference a profile via `profile_id` to inherit its `spec` and `interface` and avoid duplication. The `model` attribute must match the corresponding driver's supported model name/regex in the sensor-agent.",
	}
}

func SensorProfileDSchema() dschema.Schema {
	attrs := DSAttributes(sensorProfileAttrs())
	attrs["spec"] = dschema.SingleNestedAttribute{
		Attributes:          DSAttributes(sensorSpecAttrs()),
		Computed:            true,
		Description:         "Physical sensor characteristics inherited by sensors derived from this profile.",
		MarkdownDescription: "Physical sensor characteristics inherited by sensors derived from this profile.",
	}
	attrs["interface"] = dschema.SingleNestedAttribute{
		Attributes:          DSAttributes(sensorInterfaceAttrs()),
		Computed:            true,
		Description:         "Default interface description inherited by sensors derived from this profile.",
		MarkdownDescription: "Default interface description inherited by sensors derived from this profile.",
	}
	return dschema.Schema{
		Attributes:          attrs,
		Description:         "Fetches an existing sensor profile by its ID, returning the model/kind and the default `spec` and `interface` inherited by sensors that reference it.",
		MarkdownDescription: "Fetches an existing sensor profile by its ID, returning the model/kind and the default `spec` and `interface` inherited by sensors that reference it.",
	}
}

func sensorProfileAttrs() []BaseSchema {
	attrs := giveCommonAttributes()
	sensorProfileSpecific := []BaseSchema{
		{Name: "model", AttrType: TfString, Required: true, Desc: "sensor model, this needs to match the driver's supported model name/regex in the sensor-agent"},
		{Name: "kind", AttrType: TfString, Optional: true, Desc: "sensor kind"},
	}
	return append(attrs, sensorProfileSpecific...)
}

func SensorResourceSchema() rschema.Schema {
	attrs := ResAttributes(sensorAttrs())
	attrs["spec"] = rschema.SingleNestedAttribute{
		Attributes:          ResAttributes(sensorSpecAttrs()),
		Optional:            true,
		Description:         "Physical sensor characteristics (range, field-of-view, rates, power, communication, media and origin metadata). Inherited from the referenced sensor profile when `profile_id` is set; values declared here override profile defaults.",
		MarkdownDescription: "Physical sensor characteristics (range, field-of-view, rates, power, communication, media and origin metadata). Inherited from the referenced sensor profile when `profile_id` is set; values declared here override profile defaults.",
	}
	attrs["interface"] = rschema.SingleNestedAttribute{
		Attributes:          ResAttributes(sensorInterfaceAttrs()),
		Optional:            true,
		Description:         "Interface description for the sensor (cable, device IO, sensor IO and interface kind). Inherited from the sensor profile when `profile_id` is set.",
		MarkdownDescription: "Interface description for the sensor (cable, device IO, sensor IO and interface kind). Inherited from the sensor profile when `profile_id` is set.",
	}
	return rschema.Schema{
		Attributes:          attrs,
		Description:         "Manages a sensor attached to one or more drones. A sensor describes a physical device (e.g. camera, LiDAR, IMU) and can optionally inherit its `spec` and `interface` from an `arena_sensor_profile` via `profile_id`.",
		MarkdownDescription: "Manages a sensor attached to one or more drones.\n\nA sensor describes a physical device (e.g. camera, LiDAR, IMU) and can optionally inherit its `spec` and `interface` from an `arena_sensor_profile` via `profile_id`. The `model` attribute must match the corresponding driver's supported model name/regex in the sensor-agent.",
	}
}

func SensorDSchema() dschema.Schema {
	attrs := DSAttributes(sensorAttrs())
	attrs["spec"] = dschema.SingleNestedAttribute{
		Attributes:          DSAttributes(sensorSpecAttrs()),
		Computed:            true,
		Description:         "Physical sensor characteristics as resolved by the control plane (after applying any sensor-profile defaults).",
		MarkdownDescription: "Physical sensor characteristics as resolved by the control plane (after applying any sensor-profile defaults).",
	}
	attrs["interface"] = dschema.SingleNestedAttribute{
		Attributes:          DSAttributes(sensorInterfaceAttrs()),
		Computed:            true,
		Description:         "Interface description for the sensor as resolved by the control plane (after applying any sensor-profile defaults).",
		MarkdownDescription: "Interface description for the sensor as resolved by the control plane (after applying any sensor-profile defaults).",
	}
	return dschema.Schema{
		Attributes:          attrs,
		Description:         "Fetches an existing sensor by its ID, returning the model/kind, profile reference and the effective `spec` and `interface` after profile inheritance.",
		MarkdownDescription: "Fetches an existing sensor by its ID, returning the model/kind, profile reference and the effective `spec` and `interface` after profile inheritance.",
	}
}

func (s *SensorInterface) ToModelJSON(ctx context.Context) (iface client.SchemaSensorInterface, err error) {
	err = helper.ConvertTfModelToApiJSON(ctx, *s, &iface)

	if !s.Cable.IsNull() && !s.Cable.IsUnknown() {
		cable, ok := helper.TfMapStrToGoMap(ctx, s.Cable)
		if !ok {
			err = fmt.Errorf("failed to convert cable map")
			return
		}
		iface.Cable = &cable
	}

	if !s.DeviceIo.IsNull() && !s.DeviceIo.IsUnknown() {
		deviceIo, ok := helper.TfMapStrToGoMap(ctx, s.DeviceIo)
		if !ok {
			err = fmt.Errorf("failed to convert device_io map")
			return
		}
		iface.DeviceIo = &deviceIo
	}

	if !s.SensorIo.IsNull() && !s.SensorIo.IsUnknown() {
		sensorIo, ok := helper.TfMapStrToGoMap(ctx, s.SensorIo)
		if !ok {
			err = fmt.Errorf("failed to convert sensor_io map")
			return
		}
		iface.SensorIo = &sensorIo
	}

	return
}
