package enums

type FileType string

const (
	Image      FileType = "image"
	Mcap       FileType = "mcap"
	Ros        FileType = "ros"
	Ros2       FileType = "ros2"
	Txt        FileType = "txt"
	PointCloud FileType = "point_cloud"
	Video      FileType = "video"
)
