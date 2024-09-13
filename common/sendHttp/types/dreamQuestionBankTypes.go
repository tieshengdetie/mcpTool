package types

import "sort"

type GetPointResp struct {
	Code int     `json:"code"`
	Data []Point `json:"data"`
	Msg  string  `json:"msg"`
}

type PointInfo struct {
	Id         int    `json:"id"`
	XkwId      int    `json:"xkw_id"`
	Name       string `json:"name"`
	ParentId   int    `json:"parent_id"`
	SubjectId  int    `json:"subject_id"`
	StageId    int    `json:"stage_id"`
	CreateTime int    `json:"create_time"`
	Ordinal    int    `json:"ordinal"` // 顺序
	Depth      int    `json:"depth"`   // 层级
}

type GetBookSectionResp struct {
	Code int      `json:"code"`
	Data BookList `json:"data"`
	Msg  string   `json:"msg"`
}
type BookList struct {
	List []ListItem `json:"list"`
}

type ListItem struct {
	SectionID int64  `json:"section_id"`
	BookID    int64  `json:"book_id"`
	BookName  string `json:"book_name"`
}
type Point struct {
	Data     PointInfo `json:"data"`
	Children []Point   `json:"children"`
}

func (p Point) Sort() {
	sort.Slice(p.Children, func(i, j int) bool {
		return p.Children[i].Data.Ordinal < p.Children[j].Data.Ordinal
	})
}

func (p Point) GetDepthAndOrdinal() (int, int) {
	return p.Data.Depth, p.Data.Ordinal
}

func (p Point) GetID() int {
	return p.Data.Id
}

func (p Point) GetName() string {
	return p.Data.Name
}

func (p Point) GetChildren() []TreeNode {
	children := make([]TreeNode, len(p.Children))
	for i, child := range p.Children {
		children[i] = child
	}
	return children
}

//func (p Point) Sort() []TreeNode {
//	children := make([]TreeNode, len(p.Children))
//	for i, child := range p.Children {
//		children[i] = child
//	}
//	return children
//}
