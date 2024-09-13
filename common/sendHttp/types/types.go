package types

import "context"

type SendHttp interface {
	Config(ctx context.Context, urlKey string) (headers map[string]string, fullUrl string)
	Request(ctx context.Context, method int, data map[string]interface{}, urlKey string, result interface{}) (err error)
}

// 该接口用于转换数据类型
type TreeNode interface {
	GetID() int                     // 节点ID
	GetName() string                // 节点名称
	GetDepthAndOrdinal() (int, int) // 节点深度和序号
	Sort()                          // 排序
	GetChildren() []TreeNode        // 子节点
	//SetChildren(children []TreeNode)
}
