package model

const (
	//	SIZE_NAME_ORIGINAL string = "original"
	//	SIZE_NAME_THUMBNAIL string = "thumbnail"
	SIZE_NAME_SMALL  string = "small"
	SIZE_NAME_MEDIUM string = "medium"
	SIZE_NAME_LARGE  string = "large"
)

type Media struct {
	Images []*Image `json:"images,omitempty"`
	Videos []*Video `json:"videos,omitempty"`
}

func (m *Media) imageOfSize(size string) *Image {
	if m.Images == nil {
		return nil
	}

	for _, img := range m.Images {
		if img.SizeName == size {
			return img
		}
	}

	return nil
}

func (m *Media) videoOfSize(size string) *Video {
	if m.Videos == nil {
		return nil
	}

	for _, vid := range m.Videos {
		if vid.SizeName == size {
			return vid
		}
	}

	return nil
}

func (m *Media) SmallImage() *Image {
	return m.imageOfSize(SIZE_NAME_SMALL)
}

func (m *Media) MediumImage() *Image {
	return m.imageOfSize(SIZE_NAME_MEDIUM)
}

func (m *Media) LargeImage() *Image {
	return m.imageOfSize(SIZE_NAME_LARGE)
}

func (m *Media) SmallVideo() *Video {
	return m.videoOfSize(SIZE_NAME_SMALL)
}

func (m *Media) MediumVideo() *Video {
	return m.videoOfSize(SIZE_NAME_MEDIUM)
}

func (m *Media) LargeVideo() *Video {
	return m.videoOfSize(SIZE_NAME_LARGE)
}

type Image struct {
	URL      string `json:"url"`
	Width    int64  `json:"width,omitempty"`
	Height   int64  `json:"height,omitempty"`
	SizeName string `json:"size_name"`
}

type Video struct {
	Preview  *Image `json:"preview"`
	URL      string `json:"url"`
	Width    int64  `json:"width,omitempty"`
	Height   int64  `json:"height,omitempty"`
	SizeName string `json:"size_name"`
}
