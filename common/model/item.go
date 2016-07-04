package model

import (
	"database/sql"
	"github.com/Sirupsen/logrus"
	"github.com/yezooz/api/common/helpers"
	"github.com/yezooz/api/connection/database/postgres"
	"github.com/yezooz/null"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

var log = helpers.GetLogger("model")

type Item struct {
	Hash               string              `json:"id"`
	ContentId          string              `json:"-"`
	ContentSecondaryId null.String         `json:"-"`
	ContentCreatedAt   time.Time           `json:"-"`
	ContentUpdatedAt   null.Time           `json:"-"`
	ContentOrderBy     time.Time           `json:"-"`
	ItemType           string              `json:"item_type"`
	MediaType          string              `json:"media_type"`
	Service            *Service            `json:"service"`
	ServiceName        string              `json:"-"`
	Title              null.String         `json:"title,omitempty"`
	Description        null.String         `json:"description,omitempty"`
	Author             string              `json:"author"`
	AuthorMedia        *Media              `json:"author_media,omitempty"`
	Media              *Media              `json:"media,omitempty"`
	Tags               helpers.StringSlice `json:"tags,omitempty"`
	Location           *Location           `json:"location,omitempty"`
	URL                string              `json:"url,omitempty"`
	URLIn              null.String         `json:"url_in,omitempty"`
	URLExt             null.String         `json:"url_ext,omitempty"`
	Visibility         string              `json:"-"`
	Points             null.Int            `json:"point,omitempty"`
	Comments           null.Int            `json:"comments,omitempty"`
	IsRead             bool                `json:"is_read"`
	IsGlued            bool                `json:"is_glued"`
	ItemHash           null.String         `json:"-"`
	SubIdList          []int64             `json:"subs,omitempty"`
	CreatedAt          null.Time           `json:"created_at"`
	UpdatedAt          null.Time           `json:"-"`
}

//func (i *Item) FromES(index string) error {
//	err := elasticsearch.NewElasticsearch().GetItem(index, i.Hash, &i)
//
//	return err
//}

func (i *Item) ToElasticItem() *ElasticItem {
	e := &ElasticItem{
		Hash:             i.Hash,
		ItemType:         i.ItemType,
		MediaType:        i.MediaType,
		Service:          i.ServiceName,
		Title:            i.Title.String,
		Description:      i.Description.String,
		Author:           i.Author,
		Tags:             i.Tags,
		URL:              i.URL,
		InURL:            i.URLIn.String,
		ExtURL:           i.URLExt.String,
		Points:           i.Points.Int64,
		Comments:         i.Comments.Int64,
		IsRead:           i.IsRead,
		IsGlued:          i.IsGlued,
		SubIdList:        i.SubIdList,
		CreatedAt:        i.CreatedAt.Time,
		ContentCreatedAt: i.ContentCreatedAt,
		ContentOrderBy:   i.ContentOrderBy,
	}

	if len(i.AuthorMedia.Images) > 0 {
		for _, img := range i.AuthorMedia.Images {
			if img.SizeName == SIZE_NAME_MEDIUM {
				e.AuthorImage = img.URL
			} else if img.SizeName == SIZE_NAME_LARGE {
				e.AuthorImageLarge = img.URL
			} else {
				log.WithFields(logrus.Fields{
					"stack": string(debug.Stack()),
				}).Errorf("Invalid image size: %s", img.SizeName)
			}
		}
	}

	if len(i.Media.Images) > 0 {
		for _, img := range i.Media.Images {
			if img.SizeName == SIZE_NAME_SMALL {
				e.ImageSmall = img.URL
				e.ImageSmallHeight = img.Height
				e.ImageSmallWidth = img.Width
			} else if img.SizeName == SIZE_NAME_MEDIUM {
				e.Image = img.URL
				e.ImageHeight = img.Height
				e.ImageWidth = img.Width
			} else if img.SizeName == SIZE_NAME_LARGE {
				e.ImageLarge = img.URL
				e.ImageLargeHeight = img.Height
				e.ImageLargeWidth = img.Width
			} else {
				log.WithFields(logrus.Fields{
					"stack": string(debug.Stack()),
				}).Errorf("Invalid image size: %s", img.SizeName)
			}
		}
	}

	if len(i.Media.Videos) > 0 {
		for _, vid := range i.Media.Videos {
			if vid.SizeName == SIZE_NAME_MEDIUM {
				e.Video = vid.URL
				e.VideoHeight = vid.Height
				e.VideoWidth = vid.Width
			} else if vid.SizeName == SIZE_NAME_LARGE {
				e.VideoLarge = vid.URL
				e.VideoLargeHeight = vid.Height
				e.VideoLargeWidth = vid.Width
			} else {
				log.WithFields(logrus.Fields{
					"stack": string(debug.Stack()),
				}).Errorf("Invalid video size: %s", vid.SizeName)
			}
		}
	}

	if i.Location != nil {
		if i.Location.Name != "" {
			e.LocationName = i.Location.Name
		}
		if i.Location.Lat != 0 && i.Location.Lon != 0 {
			e.Lat = i.Location.Lat
			e.Lon = i.Location.Lon
		}
	}

	if i.UpdatedAt.Valid {
		e.UpdatedAt = i.UpdatedAt.Time
	}

	return e
}

// TODO: abstract
func (i *Item) GetService() *Service {
	if i.Service == nil {
		i.Service = ServiceByShortName(i.ServiceName)
	}

	return i.Service
}

func (i *Item) LoadById(id string) error {
	query := `SELECT
	    hash,
	    content_id,
	    content_secondary_id,
	    content_created_at,
	    content_updated_at,
	    content_order_by_date,
	    item_type,
	    media_type,
	    service,
	    title,
	    description,
	    author,
	    author_image,
	    author_image_large,
	    image,
	    image_large,
	    image_small,
	    image_width,
	    image_height,
	    image_small_width,
	    image_small_height,
	    image_large_width,
	    image_large_height,
	    video,
	    video_width,
	    video_height,
	    video_large,
	    video_large_width,
	    video_large_height,
	    tags,
	    location,
	    location_name,
	    url,
	    url_in,
	    url_ext,
	    visibility,
	    points,
	    comments,
	    item_hash,
	    created_at,
	    updated_at
	FROM
	    "item"
	WHERE hash = $1`

	if err := i.mapRow(postgres.NewPostgres().QueryRow(query, id)); err != nil {
		return err
	}

	return nil
}

func (i *Item) Delete() error {
	query := `DELETE FROM "item" WHERE hash = $1`

	_, err := postgres.NewPostgres().Exec(query, i.Hash)

	return err
}

func (i *Item) mapRow(row *sql.Row) error {
	var (
		locationName        null.String
		locationSlice       helpers.StringSlice
		tags                helpers.StringSlice
		authorImageOriginal null.String
		authorImageLarge    null.String
		imageOriginal       null.String
		imageOriginalWidth  null.Int
		imageOriginalHeight null.Int
		imageLarge          null.String
		imageLargeWidth     null.Int
		imageLargeHeight    null.Int
		imageSmall          null.String
		imageSmallWidth     null.Int
		imageSmallHeight    null.Int
		videoOriginal       null.String
		videoOriginalWidth  null.Int
		videoOriginalHeight null.Int
		videoLarge          null.String
		videoLargeWidth     null.Int
		videoLargeHeight    null.Int
	)

	err := row.Scan(
		&i.Hash,
		&i.ContentId,
		&i.ContentSecondaryId,
		&i.ContentCreatedAt,
		&i.ContentUpdatedAt,
		&i.ContentOrderBy,
		&i.ItemType,
		&i.MediaType,
		&i.ServiceName,
		&i.Title,
		&i.Description,
		&i.Author,
		&authorImageOriginal,
		&authorImageLarge,
		&imageOriginal,
		&imageLarge,
		&imageSmall,
		&imageOriginalWidth,
		&imageOriginalHeight,
		&imageSmallWidth,
		&imageSmallHeight,
		&imageLargeWidth,
		&imageLargeHeight,
		&videoOriginal,
		&videoOriginalWidth,
		&videoOriginalHeight,
		&videoLarge,
		&videoLargeWidth,
		&videoLargeHeight,
		&tags,
		&locationSlice,
		&locationName,
		&i.URL,
		&i.URLIn,
		&i.URLExt,
		&i.Visibility,
		&i.Points,
		&i.Comments,
		&i.ItemHash,
		&i.CreatedAt,
		&i.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return err
	}

	if err != nil {
		log.WithFields(logrus.Fields{
			"item_id": &i.Hash,
			"stack":   string(debug.Stack()),
		}).Error(err)

		return err
	}

	i.AuthorMedia = &Media{}
	if authorImageOriginal.Valid {
		i.AuthorMedia.Images = append(i.AuthorMedia.Images, &Image{
			SizeName: SIZE_NAME_MEDIUM,
			URL:      authorImageOriginal.String,
		})
	}
	if authorImageLarge.Valid {
		i.AuthorMedia.Images = append(i.AuthorMedia.Images, &Image{
			SizeName: SIZE_NAME_LARGE,
			URL:      authorImageLarge.String,
		})
	}

	i.Media = &Media{}
	if imageOriginal.Valid {
		i.Media.Images = append(i.Media.Images, buildImageObject(imageOriginal, imageOriginalHeight, imageOriginalWidth, SIZE_NAME_MEDIUM))
	}
	if imageSmall.Valid {
		i.Media.Images = append(i.Media.Images, buildImageObject(imageSmall, imageSmallHeight, imageSmallWidth, SIZE_NAME_SMALL))
	}
	if imageLarge.Valid {
		i.Media.Images = append(i.Media.Images, buildImageObject(imageLarge, imageLargeHeight, imageLargeWidth, SIZE_NAME_LARGE))
	}

	if videoOriginal.Valid {
		i.Media.Videos = append(i.Media.Videos, buildVideoObject(videoOriginal, videoOriginalHeight, videoOriginalWidth, SIZE_NAME_MEDIUM))
	}
	if videoLarge.Valid {
		i.Media.Videos = append(i.Media.Videos, buildVideoObject(videoLarge, videoLargeHeight, videoLargeWidth, SIZE_NAME_LARGE))
	}

	i.Tags = make([]string, len(tags))
	for inx, tag := range tags {
		if strings.HasSuffix(tag, ",") {
			i.Tags[inx] = tag[:len(tag)-1]
		} else {
			i.Tags[inx] = tag
		}
	}

	location := ParseLocation(locationSlice, locationName.String)
	i.Location = &location

	return nil
}

func ParseLocation(slice helpers.StringSlice, name string) Location {
	if len(slice) == 0 {
		if name != "" {
			return Location{
				Name: name,
			}
		}
		return Location{}
	}

	lat := parseLocationItem(slice[0])
	lon := parseLocationItem(slice[1])

	if name != "" {
		return Location{
			Name: name,
			Lat:  lat,
			Lon:  lon,
		}
	}

	return Location{
		Lat: lat,
		Lon: lon,
	}
}

func parseLocationItem(value string) float64 {
	f, err := strconv.ParseFloat(value, 64)

	if err != nil {
		return -1
	}

	return f
}

func buildImageObject(url null.String, height null.Int, width null.Int, name string) *Image {
	m := &Image{
		URL:      url.String,
		SizeName: name,
	}

	if height.Valid {
		m.Height = height.Int64
	}
	if width.Valid {
		m.Width = width.Int64
	}

	return m
}

func buildVideoObject(url null.String, height null.Int, width null.Int, name string) *Video {
	m := &Video{
		URL:      url.String,
		SizeName: name,
	}

	if height.Valid {
		m.Height = height.Int64
	}
	if width.Valid {
		m.Width = width.Int64
	}

	return m
}
