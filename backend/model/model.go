package model

import (
	"time"

	"gorm.io/gorm"
)

type Teacher struct {
	gorm.Model
	Name    string `gorm:"column:name;type:varchar(100)" json:"name"`
	ImgURL  string `gorm:"column:img_url;type:varchar(255);" json:"img"`
	LinkURL string `gorm:"column:link_url;type:varchar(255)" json:"link"`
	MdURL   string `gorm:"column:md_url;type:varchar(255)" json:"md"`
	Profile string `gorm:"column:profile;type:varchar(255)" json:"profile"`
	Rank    int    `gorm:"column:rank;type:integer" json:"rank"`
}

type News struct {
	gorm.Model
	Title       string    `gorm:"column:title;type:varchar(255)" json:"title"`
	MdURL       string    `gorm:"column:md_url;type:varchar(255)" json:"md"`
	ImgFolder   string    `gorm:"column:img_folder;type:varchar(255)" json:"img_folder"`
	Abstract    string    `gorm:"column:abstract;type:varchar(255)" json:"abstract"`
	PublishedAt time.Time `gorm:"column:time;type:timestamp" json:"time"`
	Views       int64     `gorm:"column:views;type:bigint" json:"views"`
}

type Student struct {
	gorm.Model
	Name     string `gorm:"column:name;type:varchar(100)" json:"name"`
	ImgURL   string `gorm:"column:img_url;type:varchar(255)" json:"img"`
	Category string `gorm:"column:category;type:varchar(100)" json:"category"`
	MdURL    string `gorm:"column:md_url;type:varchar(255)" json:"md"`
	Profile  string `gorm:"column:profile;type:varchar(255)" json:"profile"`
	Grade    int    `gorm:"column:grade;type:integer" json:"grade"`
}

type Gradua struct {
	gorm.Model
	Grade    string `gorm:"column:grade;type:varchar(100)" json:"grade"`
	Name     string `gorm:"column:name;type:varchar(100)" json:"name"`
	Major    string `gorm:"column:major;type:varchar(100)" json:"major"`
	Work     string `gorm:"column:work;type:varchar(100)" json:"work"`
	Category string `gorm:"column:category;type:varchar(100)" json:"category"`
}

type Composition struct {
	gorm.Model
	Name    string `gorm:"column:name;type:varchar(100)" json:"name"`
	Time    string `gorm:"column:time;type:varchar(100)" json:"time"`
	Award   string `gorm:"column:award;type:varchar(100)" json:"award"`
	Teacher string `gorm:"column:teacher;type:varchar(100)" json:"teacher"`
}

type Award struct {
	gorm.Model
	Name    string `gorm:"column:name;type:varchar(100)" json:"name"`
	ImgURL  string `gorm:"column:img_url;type:varchar(255);" json:"img"`
	LinkURL string `gorm:"column:link_url;type:varchar(255)" json:"link"`
	MdURL   string `gorm:"column:md_url;type:varchar(255)" json:"md"`
	Profile string `gorm:"column:profile;type:varchar(255)" json:"profile"`
	Rank    int    `gorm:"column:rank;type:integer" json:"rank"`
}

type TeachAward struct {
	gorm.Model
	Time  string `gorm:"column:time;type:varchar(255);" json:"time"`
	Grade string `gorm:"column:grade;type:varchar(255)" json:"grade"`
	Level string `gorm:"column:level;type:varchar(255)" json:"level"`
	Name  string `gorm:"column:name;type:varchar(255)" json:"name"`
	Man   string `gorm:"column:man;type:varchar(100)" json:"man"`
	Rank  int    `gorm:"column:rank;type:integer" json:"rank"`
}

type Project struct {
	gorm.Model
	Name   string `gorm:"column:name;type:varchar(255)" json:"name"`
	Source string `gorm:"column:source;type:varchar(100)" json:"source"`
	Time   string `gorm:"column:time;type:varchar(255);" json:"time"`
}
