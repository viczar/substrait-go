// SPDX-License-Identifier: Apache-2.0

package substraitproto

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	substraitgo "github.com/substrait-io/substrait-go/v9"
	"github.com/substrait-io/substrait-go/v9/expr"
	"github.com/substrait-io/substrait-go/v9/extensions"
	proto "github.com/substrait-io/substrait-protobuf/go/substraitpb"
)

func emitCommon(mapping ...int32) *proto.RelCommon {
	return &proto.RelCommon{
		EmitKind: &proto.RelCommon_Emit_{
			Emit: &proto.RelCommon_Emit{OutputMapping: mapping},
		},
	}
}

func twoColReadProto(common *proto.RelCommon) *proto.Rel {
	return &proto.Rel{
		RelType: &proto.Rel_Read{
			Read: &proto.ReadRel{
				Common: common,
				BaseSchema: &proto.NamedStruct{
					Names: []string{"a", "b"},
					Struct: &proto.Type_Struct{
						Nullability: proto.Type_NULLABILITY_REQUIRED,
						Types: []*proto.Type{
							{Kind: &proto.Type_I64_{I64: &proto.Type_I64{Nullability: proto.Type_NULLABILITY_REQUIRED}}},
							{Kind: &proto.Type_String_{String_: &proto.Type_String{Nullability: proto.Type_NULLABILITY_REQUIRED}}},
						},
					},
				},
				ReadType: &proto.ReadRel_NamedTable_{
					NamedTable: &proto.ReadRel_NamedTable{Names: []string{"t"}},
				},
			},
		},
	}
}

func TestRelFromProtoRejectsOutOfRangeEmit(t *testing.T) {
	reg := expr.NewEmptyExtensionRegistry(extensions.GetDefaultCollectionWithNoError())
	directRead := twoColReadProto(&proto.RelCommon{
		EmitKind: &proto.RelCommon_Direct_{Direct: &proto.RelCommon_Direct{}},
	})
	trueLit := &proto.Expression{
		RexType: &proto.Expression_Literal_{
			Literal: &proto.Expression_Literal{
				LiteralType: &proto.Expression_Literal_Boolean{Boolean: true},
			},
		},
	}

	for _, tc := range []struct {
		name string
		rel  *proto.Rel
	}{
		{
			name: "read emit index equals field count",
			rel:  twoColReadProto(emitCommon(2)),
		},
		{
			name: "read emit index negative",
			rel:  twoColReadProto(emitCommon(-1)),
		},
		{
			name: "filter emit index out of range",
			rel: &proto.Rel{RelType: &proto.Rel_Filter{Filter: &proto.FilterRel{
				Common:    emitCommon(0, 5),
				Input:     directRead,
				Condition: trueLit,
			}}},
		},
		{
			name: "project emit index out of range",
			rel: &proto.Rel{RelType: &proto.Rel_Project{Project: &proto.ProjectRel{
				Common:      emitCommon(3),
				Input:       directRead,
				Expressions: []*proto.Expression{trueLit},
			}}},
		},
		{
			name: "join left semi emit references dropped right column",
			rel: &proto.Rel{RelType: &proto.Rel_Join{Join: &proto.JoinRel{
				Common:     emitCommon(2),
				Left:       directRead,
				Right:      directRead,
				Expression: trueLit,
				Type:       proto.JoinRel_JOIN_TYPE_LEFT_SEMI,
			}}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := RelFromProto(tc.rel, reg)
			require.Error(t, err)
			assert.ErrorIs(t, err, substraitgo.ErrInvalidRel)
		})
	}
}

func TestPlanFromProtoRejectsOutOfRangeEmitWithoutPanicking(t *testing.T) {
	p := &proto.Plan{
		Relations: []*proto.PlanRel{
			{
				RelType: &proto.PlanRel_Root{
					Root: &proto.RelRoot{
						Input: twoColReadProto(emitCommon(6)),
						Names: []string{"c0"},
					},
				},
			},
		},
	}
	_, err := PlanFromProto(p, extensions.GetDefaultCollectionWithNoError())
	require.Error(t, err)
	assert.ErrorIs(t, err, substraitgo.ErrInvalidRel)
}
