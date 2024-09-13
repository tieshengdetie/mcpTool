package types

type GetCourseIDResp struct {
	Status int      `json:"status"`
	Data   []Course `json:"data"`
}

type Course struct {
	Name string `json:"name"`
	Id   int    `json:"id"`
}

type GetKeypointTreeResp struct {
	Status int              `json:"status"`
	Data   KeypointTreeData `json:"data"`
}

type KeypointTreeData struct {
	Keypoint   Keypoint   `json:"keypoint"`
	Name       string     `json:"name"`
	LongName   string     `json:"long_name"`
	ShortName  string     `json:"short_name"`
	Category   []Category `json:"category"`
	Id         int        `json:"id"`
	Stage      int        `json:"stage"`
	Subject    int        `json:"subject"`
	UpdateTime int        `json:"update_time"`
	Version    int        `json:"version"`
}

type Keypoint struct {
	Id       int        `json:"id"`
	Name     string     `json:"name"`
	Children []Keypoint `json:"children"`
}

// 无排序
func (k Keypoint) Sort() {
}

// 无节点序号
func (k Keypoint) GetDepthAndOrdinal() (int, int) {
	return 0, 0
}

func (k Keypoint) GetID() int {
	return k.Id
}

func (k Keypoint) GetName() string {
	return k.Name
}

func (k Keypoint) GetChildren() []TreeNode {
	children := make([]TreeNode, len(k.Children))
	for i, child := range k.Children {
		children[i] = child
	}
	return children
}

type Category struct {
	Name string `json:"name"`
	Id   int    `json:"id"`
}
