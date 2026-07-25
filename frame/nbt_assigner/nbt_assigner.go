package nbt_assigner

import (
	"context"

	protocol_pb "github.com/HonLaderDev/HonLader-core-api/pb/minecraft/protocol"
)

// PlaceNBTBlockResult 是制作 NBT 方块后的结果。
type PlaceNBTBlockResult struct {
	CanFast  bool
	UniqueID string
	Offset   *protocol_pb.BlockPos
}

// NBTAssigner 规定 NBT 方块放置客户端的标准形状。
type NBTAssigner interface {
	// NewConsole 创建或重置 NBT 操作台。
	NewConsole(ctx context.Context, dimensionID uint32, center *protocol_pb.BlockPos) error
	// ChangeConsolePosition 切换 NBT 操作台位置。
	ChangeConsolePosition(ctx context.Context, dimensionID uint32, center *protocol_pb.BlockPos) error
	// PlaceNBTBlock 试图制作一个新的 NBT 方块。
	PlaceNBTBlock(ctx context.Context, blockName string, blockStates map[string]any, blockNBT map[string]any) (PlaceNBTBlockResult, error)
}
