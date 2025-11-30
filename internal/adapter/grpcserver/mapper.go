package grpcserver

import (
	pb "table_link_be/api/grpc/gen/go/proto/tm_item"
	"table_link_be/internal/domain"
)

func ToProtoItem(item domain.TMItem) *pb.TMItemData {
	return &pb.TMItemData{
		Uuid:   item.UUID,
		Name:   item.Name,
		Price:  item.Price,
		Status: item.Status,
	}
}
