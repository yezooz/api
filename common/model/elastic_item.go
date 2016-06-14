package model

import (
	"github.com/yezooz/null"
	"time"
)

type ElasticItem struct {
	Hash             string    `json:"id"`
	Author           string    `json:"author"`
	AuthorImage      string    `json:"author_image,omitempty"`
	AuthorImageLarge string    `json:"author_image_large,omitempty"`
	Image            string    `json:"image,omitempty"`
	ImageWidth       int64     `json:"image_width,omitempty"`
	ImageHeight      int64     `json:"image_height,omitempty"`
	ImageLarge       string    `json:"image_large,omitempty"`
	ImageLargeWidth  int64     `json:"image_large_width,omitempty"`
	ImageLargeHeight int64     `json:"image_large_height,omitempty"`
	ImageSmall       string    `json:"image_small,omitempty"`
	ImageSmallWidth  int64     `json:"image_small_width,omitempty"`
	ImageSmallHeight int64     `json:"image_small_height,omitempty"`
	Video            string    `json:"video,omitempty"`
	VideoWidth       int64     `json:"video_width,omitempty"`
	VideoHeight      int64     `json:"video_height,omitempty"`
	VideoLarge       string    `json:"video_large,omitempty"`
	VideoLargeWidth  int64     `json:"video_large_width,omitempty"`
	VideoLargeHeight int64     `json:"video_large_height,omitempty"`
	ItemType         string    `json:"item_type,omitempty"`
	MediaType        string    `json:"media_type"`
	Service          string    `json:"service"`
	Title            string    `json:"title,omitempty"`
	Description      string    `json:"description,omitempty"`
	URL              string    `json:"url"`
	InURL            string    `json:"url_in,omitempty"`
	ExtURL           string    `json:"url_ext,omitempty"`
	Tags             []string  `json:"tags,omitempty"`
	IsRead           bool      `json:"read,omitempty"`
	IsGlued          bool      `json:"glued,omitempty"`
	Lat              float64   `json:"lat,omitempty"`
	Lon              float64   `json:"lon,omitempty"`
	LocationName     string    `json:"location_name,omitempty"`
	Points           int64     `json:"points,omitempty"`
	Comments         int64     `json:"comments,omitempty"`
	SubIdList        []int64   `json:"subs"`
	ContentCreatedAt time.Time `json:"content_created_at"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at,omitempty"`
	ContentOrderBy   time.Time `json:"content_order_by"`
}

func (e *ElasticItem) ToItem() *Item {
	i := &Item{
		Hash:      e.Hash,
		ItemType:  e.ItemType,
		MediaType: e.MediaType,
		Service: &Service{
			ShortName: e.Service,
		},
		Title:       null.StringFrom(e.Title),
		Description: null.StringFrom(e.Description),
		Author:      e.Author,
		Tags:        e.Tags,
		URL:         e.URL,
		URLExt:      null.StringFrom(e.ExtURL),
		URLIn:       null.StringFrom(e.InURL),
		Points:      null.IntFrom(int64(e.Points)),
		Comments:    null.IntFrom(int64(e.Comments)),
		SubIdList:   e.SubIdList,
		IsRead:      e.IsRead,
		IsGlued:     e.IsGlued,
		CreatedAt:   null.TimeFrom(e.ContentOrderBy),
		UpdatedAt:   null.TimeFrom(e.UpdatedAt),
	}

	if e.AuthorImage != "" || e.AuthorImageLarge != "" {
		i.AuthorMedia = &Media{
			Images: []*Image{},
		}

		if e.AuthorImage != "" {
			i.AuthorMedia.Images = append(i.AuthorMedia.Images, &Image{
				URL:      e.AuthorImage,
				SizeName: SIZE_NAME_SMALL,
			})
		}

		if e.AuthorImageLarge != "" {
			i.AuthorMedia.Images = append(i.AuthorMedia.Images, &Image{
				URL:      e.AuthorImage,
				SizeName: SIZE_NAME_LARGE,
			})
		}
	}

	if e.Image != "" || e.ImageSmall != "" || e.ImageLarge != "" {
		i.Media = &Media{
			Images: []*Image{},
		}

		if e.Image != "" {
			i.Media.Images = append(i.Media.Images, &Image{
				URL:      e.Image,
				Width:    e.ImageWidth,
				Height:   e.ImageHeight,
				SizeName: SIZE_NAME_MEDIUM,
			})
		}

		if e.ImageSmall != "" {
			i.Media.Images = append(i.Media.Images, &Image{
				URL:      e.ImageSmall,
				Width:    e.ImageSmallWidth,
				Height:   e.ImageSmallHeight,
				SizeName: SIZE_NAME_SMALL,
			})
		}

		if e.ImageLarge != "" {
			i.Media.Images = append(i.Media.Images, &Image{
				URL:      e.ImageLarge,
				Width:    e.ImageLargeWidth,
				Height:   e.ImageLargeHeight,
				SizeName: SIZE_NAME_LARGE,
			})
		}
	}

	if e.Video != "" || e.VideoLarge != "" {
		i.Media.Videos = []*Video{}

		if e.Video != "" {
			i.Media.Videos = append(i.Media.Videos, &Video{
				URL:      e.Video,
				Width:    e.VideoWidth,
				Height:   e.VideoHeight,
				SizeName: SIZE_NAME_MEDIUM,
			})
		}

		if e.VideoLarge != "" {
			i.Media.Videos = append(i.Media.Videos, &Video{
				URL:      e.VideoLarge,
				Width:    e.VideoLargeWidth,
				Height:   e.VideoLargeHeight,
				SizeName: SIZE_NAME_LARGE,
			})
		}
	}

	if e.LocationName != "" || e.Lon != 0 || e.Lat != 0 {
		i.Location = &Location{}

		if e.LocationName != "" {
			i.Location.Name = e.LocationName
		}

		if e.Lon != 0 {
			i.Location.Lon = e.Lon
		}

		if e.Lat != 0 {
			i.Location.Lat = e.Lat
		}
	}

	return i
}
