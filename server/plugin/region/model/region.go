package model

// Region 县以上行政区划。code 为 12 位，6 位行政区划码右侧补 0。
type Region struct {
	Code       string `json:"code" gorm:"column:code;primaryKey;type:varchar(12);comment:区划代码"`
	Name       string `json:"name" gorm:"column:name;type:varchar(64);comment:名称"`
	ParentCode string `json:"parentCode" gorm:"column:parent_code;type:varchar(12);index:idx_region_parent_level;comment:上级代码"`
	Level      int    `json:"level" gorm:"column:level;index:idx_region_parent_level;comment:1省 2市 3县"`
	AreaCode   string `json:"areaCode" gorm:"column:area_code;type:varchar(4);comment:电话区号"`
	PostCode   string `json:"postCode" gorm:"column:post_code;type:varchar(6);comment:主邮编"`
	Enabled    int    `json:"enabled" gorm:"column:enabled;default:1;comment:1启用 0停用"`
}

func (Region) TableName() string {
	return "sys_region"
}

type RegionView struct {
	Region
	ParentName string `json:"parentName" gorm:"column:parent_name"`
}
