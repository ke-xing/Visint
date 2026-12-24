package api

import (
	"backend/config"
	"backend/model"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

type NewsResponse struct {
	Title       string    `json:"title"`
	MdURL       string    `json:"md"`
	Imgs        []string  `json:"imgs"`
	Id          uint      `json:"id"`
	Abstract    string    `json:"abstract"`
	PublishedAt time.Time `json:"time"`
	Views       int64     `json:"views"`
	ImgFolder   string    `json:"folder"`
}

func isImageFile(filename string) bool {
	fileExtension := strings.ToLower(filepath.Ext(filename))
	return fileExtension == ".jpg" || fileExtension == ".jpeg" || fileExtension == ".png" || fileExtension == ".gif"
}
func GetNewsImages(imgFolder string) ([]string, error) {
	var imgs []string
	protocolPrefix := "https://icit.bjtu.edu.cn/backend/"

	imgFolder = strings.TrimPrefix(imgFolder, protocolPrefix)
	err := filepath.Walk(imgFolder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && isImageFile(path) {
			relPath, err := filepath.Rel(imgFolder, path)
			if err != nil {
				return nil
			}
			imgs = append(imgs, protocolPrefix+imgFolder+"/"+relPath)
		}
		return nil
	})

	return imgs, err
}

func GetNews(c *fiber.Ctx) error {
	newsList, err := model.GetAllNews(config.DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve news",
		})
	}

	newsResponses := make([]NewsResponse, len(newsList))

	for i, news := range newsList {
		imgs, err := GetNewsImages(news.ImgFolder)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to retrieve images",
			})
		}

		newsResponses[i] = NewsResponse{
			Title:       news.Title,
			MdURL:       news.MdURL,
			Imgs:        imgs,
			Id:          news.ID,
			Abstract:    news.Abstract,
			PublishedAt: news.PublishedAt,
			Views:       news.Views,
			ImgFolder:   news.ImgFolder,
		}
	}

	return c.JSON(newsResponses)
}

func GetTeachers(c *fiber.Ctx) error {

	teachers, err := model.GetAllTeachers(config.DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve teachers",
		})
	}

	return c.JSON(teachers)
}

func GetStudents(c *fiber.Ctx) error {
	students, err := model.GetAllStudents(config.DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve students",
		})
	}

	return c.JSON(students)
}

func GetAwards(c *fiber.Ctx) error {
	awards, err := model.GetAllAwards(config.DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve students",
		})
	}

	return c.JSON(awards)
}

func GetTeachAwards(c *fiber.Ctx) error {
	awards, err := model.GetAllTeachAward(config.DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve students",
		})
	}

	return c.JSON(awards)
}

func GetGraduas(c *fiber.Ctx) error {
	graduas, err := model.GetAllGradua(config.DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve students",
		})
	}

	return c.JSON(graduas)
}

func GetComposition(c *fiber.Ctx) error {
	graduas, err := model.GetAllComposition(config.DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve students",
		})
	}

	return c.JSON(graduas)
}

func GetProject(c *fiber.Ctx) error {
	graduas, err := model.GetAllProjects(config.DB)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve students",
		})
	}

	return c.JSON(graduas)
}

func CreateTeacher(c *fiber.Ctx) error {

	type TeacherData struct {
		Name    string `json:"name"`
		Link    string `json:"link"`
		Rank    int    `json:"rank"`
		Content string `json:"content"`
		Img     string `json:"img"`
		Md      string `json:"md"`
	}

	// 读取请求体中的JSON数据
	var teacherData TeacherData
	err := json.Unmarshal(c.Body(), &teacherData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	name, err := requiredText(teacherData.Name, "教师姓名", 100)
	if err != nil {
		return badValidation(c, err)
	}
	link, err := validateBJTUURL(teacherData.Link, "个人主页", true)
	if err != nil {
		return badValidation(c, err)
	}
	if err := validateRank(teacherData.Rank); err != nil {
		return badValidation(c, err)
	}
	content, err := requiredContent(teacherData.Content, "教师简介", maxTextContentBytes)
	if err != nil {
		return badValidation(c, err)
	}
	img, err := validatePublicImageURL(teacherData.Img, "头像地址", false)
	if err != nil {
		return badValidation(c, err)
	}
	md, err := validatePublicAssetPath(teacherData.Md, "文档地址")
	if err != nil {
		return badValidation(c, err)
	}

	mdFilePath, err := resolvePublicPath(md)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("文档路径无效")
	}

	// 打开文件，使用os.O_WRONLY|os.O_CREATE|os.O_TRUNC模式
	file, err := os.OpenFile(mdFilePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存文档失败")
	}
	defer file.Close()

	// 将接收到的字符串内容转换为字节切片，以便写入文件
	contentBytes := []byte(content)

	// 将内容写入文件
	_, err = file.Write(contentBytes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存文档失败")
	}

	var teacher model.Teacher

	teacher.ImgURL = img
	teacher.MdURL = md
	teacher.Name = name
	teacher.Rank = teacherData.Rank
	teacher.LinkURL = link

	err = model.CreateTeacher(config.DB, &teacher)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create teacher",
		})
	}

	return c.JSON(teacher)
}

func CreateGradua(c *fiber.Ctx) error {
	type StudentData struct {
		Name     string `json:"name"`
		Category string `json:"category"`
		Grade    string `json:"grade"`
		Work     string `json:"work"`
		Major    string `json:"major"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	name, err := requiredText(studentData.Name, "姓名", 100)
	if err != nil {
		return badValidation(c, err)
	}
	category, err := requiredText(studentData.Category, "学历", 100)
	if err != nil {
		return badValidation(c, err)
	}
	category, err = validateGraduaCategory(category)
	if err != nil {
		return badValidation(c, err)
	}
	grade, err := requiredText(studentData.Grade, "毕业年份", 100)
	if err != nil {
		return badValidation(c, err)
	}
	major, err := optionalText(studentData.Major, "专业", 100)
	if err != nil {
		return badValidation(c, err)
	}
	work, err := optionalText(studentData.Work, "毕业去向", 100)
	if err != nil {
		return badValidation(c, err)
	}

	var student model.Gradua

	student.Work = work
	student.Major = major
	student.Name = name
	student.Grade = grade
	student.Category = category

	err = model.CreateGradua(config.DB, &student)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create teacher",
		})
	}

	return c.JSON(student)
}

func CreateComposition(c *fiber.Ctx) error {
	type StudentData struct {
		Name    string `json:"name"`
		Time    string `json:"time"`
		Teacher string `json:"teacher"`
		Award   string `json:"award"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	name, err := requiredText(studentData.Name, "竞赛名称", 100)
	if err != nil {
		return badValidation(c, err)
	}
	eventTime, err := optionalText(studentData.Time, "竞赛时间", 100)
	if err != nil {
		return badValidation(c, err)
	}
	teacher, err := optionalText(studentData.Teacher, "指导教师", 100)
	if err != nil {
		return badValidation(c, err)
	}
	award, err := optionalText(studentData.Award, "奖项", 100)
	if err != nil {
		return badValidation(c, err)
	}

	var student model.Composition

	student.Teacher = teacher
	student.Time = eventTime
	student.Name = name
	student.Award = award

	err = model.CreateComposition(config.DB, &student)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create teacher",
		})
	}

	return c.JSON(student)
}

func CreateNews(c *fiber.Ctx) error {
	type TeacherData struct {
		Title       string `json:"title"`
		Abstract    string `json:"abstract"`
		ID          int    `json:"id"`
		Content     string `json:"content"`
		Views       int64  `json:"views"`
		Md          string `json:"md"`
		PublishedAt string `json:"time"`
		ImgFolder   string `json:"folder"`
	}

	// 读取请求体中的JSON数据
	var teacherData TeacherData
	err := json.Unmarshal(c.Body(), &teacherData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	title, err := requiredText(teacherData.Title, "新闻标题", 255)
	if err != nil {
		return badValidation(c, err)
	}
	abstract, err := requiredText(teacherData.Abstract, "新闻摘要", 255)
	if err != nil {
		return badValidation(c, err)
	}
	md, err := validatePublicAssetPath(teacherData.Md, "文档地址")
	if err != nil {
		return badValidation(c, err)
	}
	folder, err := validatePublicFolder(teacherData.ImgFolder)
	if err != nil {
		return badValidation(c, err)
	}
	publishedAt, err := validatePublishedAt(teacherData.PublishedAt)
	if err != nil {
		return badValidation(c, err)
	}
	if len(teacherData.Content) > maxMarkdownBytes {
		return badValidation(c, validationError("新闻正文超过大小限制"))
	}

	var teacher model.News

	teacher.Title = title
	teacher.MdURL = md
	teacher.Abstract = abstract
	teacher.Views = 0
	teacher.ImgFolder = "https://icit.bjtu.edu.cn/backend/public/" + folder
	teacher.PublishedAt = publishedAt

	err = model.CreateNews(config.DB, &teacher)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create teacher",
		})
	}

	return c.JSON(teacher)
}

func CreateStudent(c *fiber.Ctx) error {
	type StudentData struct {
		Name     string `json:"name"`
		Category string `json:"category"`
		Grade    int    `json:"grade"`
		Content  string `json:"content"`
		Img      string `json:"img"`
		Md       string `json:"md"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	name, err := requiredText(studentData.Name, "学生姓名", 100)
	if err != nil {
		return badValidation(c, err)
	}
	category, err := validateStudentCategory(studentData.Category)
	if err != nil {
		return badValidation(c, err)
	}
	if err := validateYear(studentData.Grade); err != nil {
		return badValidation(c, err)
	}
	content, err := requiredContent(studentData.Content, "学生简介", maxTextContentBytes)
	if err != nil {
		return badValidation(c, err)
	}
	img, err := validatePublicImageURL(studentData.Img, "头像地址", false)
	if err != nil {
		return badValidation(c, err)
	}
	md, err := validatePublicAssetPath(studentData.Md, "文档地址")
	if err != nil {
		return badValidation(c, err)
	}

	mdFilePath, err := resolvePublicPath(md)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("文档路径无效")
	}

	// 打开文件，使用os.O_WRONLY|os.O_CREATE|os.O_TRUNC模式
	file, err := os.OpenFile(mdFilePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存文档失败")
	}
	defer file.Close()

	// 将接收到的字符串内容转换为字节切片，以便写入文件
	contentBytes := []byte(content)

	// 将内容写入文件
	_, err = file.Write(contentBytes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存文档失败")
	}

	var student model.Student

	student.ImgURL = img
	student.MdURL = md
	student.Name = name
	student.Grade = studentData.Grade
	student.Category = category

	err = model.CreateStudent(config.DB, &student)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create teacher",
		})
	}

	return c.JSON(student)
}

func CreateAward(c *fiber.Ctx) error {
	type TeacherData struct {
		Name string `json:"name"`

		Rank    int    `json:"rank"`
		Content string `json:"content"`
		Img     string `json:"img"`
		Md      string `json:"md"`
	}

	// 读取请求体中的JSON数据
	var teacherData TeacherData
	err := json.Unmarshal(c.Body(), &teacherData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	name, err := requiredText(teacherData.Name, "荣誉名称", 100)
	if err != nil {
		return badValidation(c, err)
	}
	if err := validateRank(teacherData.Rank); err != nil {
		return badValidation(c, err)
	}
	content, err := requiredContent(teacherData.Content, "荣誉简介", maxTextContentBytes)
	if err != nil {
		return badValidation(c, err)
	}
	img, err := validatePublicImageURL(teacherData.Img, "图片地址", false)
	if err != nil {
		return badValidation(c, err)
	}
	md, err := validatePublicAssetPath(teacherData.Md, "文档地址")
	if err != nil {
		return badValidation(c, err)
	}

	mdFilePath, err := resolvePublicPath(md)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("文档路径无效")
	}

	// 打开文件，使用os.O_WRONLY|os.O_CREATE|os.O_TRUNC模式
	file, err := os.OpenFile(mdFilePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存文档失败")
	}
	defer file.Close()

	// 将接收到的字符串内容转换为字节切片，以便写入文件
	contentBytes := []byte(content)

	// 将内容写入文件
	_, err = file.Write(contentBytes)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存文档失败")
	}

	var teacher model.Award

	teacher.ImgURL = img
	teacher.MdURL = md
	teacher.Name = name
	teacher.Rank = teacherData.Rank

	err = model.CreateAward(config.DB, &teacher)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create teacher",
		})
	}

	return c.JSON(teacher)
}
func CreateProject(c *fiber.Ctx) error {
	type StudentData struct {
		Name   string `json:"name"`
		Time   string `json:"time"`
		Source string `json:"source"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	name, err := requiredText(studentData.Name, "项目名称", 255)
	if err != nil {
		return badValidation(c, err)
	}
	projectTime, err := optionalText(studentData.Time, "项目时间", 255)
	if err != nil {
		return badValidation(c, err)
	}
	source, err := optionalText(studentData.Source, "项目来源", 100)
	if err != nil {
		return badValidation(c, err)
	}

	var student model.Project

	student.Time = projectTime
	student.Source = source
	student.Name = name

	err = model.CreateProject(config.DB, &student)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create teacher",
		})
	}

	return c.JSON(student)
}

func CreateTeachAward(c *fiber.Ctx) error {
	type StudentData struct {
		Name  string `json:"name"`
		Time  string `json:"time"`
		Grade string `json:"grade"`
		Man   string `json:"man"`
		Level string `json:"level"`
		Rank  int    `json:"rank"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	name, err := requiredText(studentData.Name, "教学成果名称", 255)
	if err != nil {
		return badValidation(c, err)
	}
	awardTime, err := optionalText(studentData.Time, "获奖时间", 255)
	if err != nil {
		return badValidation(c, err)
	}
	grade, err := optionalText(studentData.Grade, "获奖级别", 255)
	if err != nil {
		return badValidation(c, err)
	}
	man, err := optionalText(studentData.Man, "完成人", 100)
	if err != nil {
		return badValidation(c, err)
	}
	level, err := optionalText(studentData.Level, "等级", 255)
	if err != nil {
		return badValidation(c, err)
	}
	if err := validateRank(studentData.Rank); err != nil {
		return badValidation(c, err)
	}

	var student model.TeachAward

	student.Time = awardTime
	student.Man = man
	student.Name = name
	student.Grade = grade
	student.Level = level
	student.Rank = studentData.Rank

	err = model.CreateTeachAward(config.DB, &student)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create teacher",
		})
	}

	return c.JSON(student)
}

func AppHeader(c *fiber.Ctx) error {

	img_urls := []string{
		"https://icit.bjtu.edu.cn/backend/public/img/header/logo.png",
		"https://icit.bjtu.edu.cn/backend/public/img/header/bjtu.png",
	}
	response := map[string]interface{}{
		"img_urls": img_urls,
	}
	jsonData, err := json.Marshal(response)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to marshal JSON"})
	}

	return c.Status(fiber.StatusOK).Send(jsonData)

}

func Index(c *fiber.Ctx) error {

	img_urls, _ := GetNewsImages("./public/img/index")
	response := map[string]interface{}{
		"img_urls": img_urls,
	}
	jsonData, err := json.Marshal(response)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to marshal JSON"})
	}

	return c.Status(fiber.StatusOK).Send(jsonData)
}

func Profile(c *fiber.Ctx) error {

	dir := "public/img/profile"

	var imgData []string

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 检查文件扩展名是否为常见图片格式
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".jpg" || ext == ".png" || ext == ".jpeg" {

			publicPart := ""
			if index := strings.Index(path, "public"); index != -1 {
				publicPart = path[index:]
			}

			// 拼接字符串
			finalUrl := "https://icit.bjtu.edu.cn/backend/" + publicPart
			imgData = append(imgData, finalUrl)
		}

		return nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("遍历目录出错: %v", err))
	}
	response := map[string]interface{}{
		"img_urls": imgData,
	}
	// 将图片数据转换为JSON格式
	jsonData, err := json.Marshal(response)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("生成JSON数据出错: %v", err))
	}

	// 设置响应头为JSON类型并返回数据
	c.Set(fiber.HeaderContentType, "application/json")
	return c.Send(jsonData)
}

func Team(c *fiber.Ctx) error {

	dir := "public/img/team"

	var imgData []struct {
		URL string `json:"url"`
		Des string `json:"des"`
	}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 检查文件扩展名是否为常见图片格式
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".jpg" || ext == ".png" || ext == ".jpeg" {

			publicPart := ""
			if index := strings.Index(path, "public"); index != -1 {
				publicPart = path[index:]
			}
			fileName := d.Name()
			ext := filepath.Ext(fileName)
			// 去除后缀，返回文件名部分
			result := fileName[:len(fileName)-len(ext)]
			// 拼接字符串
			finalUrl := "https://icit.bjtu.edu.cn/backend/" + publicPart
			imgData = append(imgData, struct {
				URL string `json:"url"`
				Des string `json:"des"`
			}{
				URL: finalUrl,
				Des: result,
			})
		}

		return nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("遍历目录出错: %v", err))
	}

	// 将图片数据转换为JSON格式
	jsonData, err := json.Marshal(imgData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("生成JSON数据出错: %v", err))
	}

	// 设置响应头为JSON类型并返回数据
	c.Set(fiber.HeaderContentType, "application/json")
	return c.Send(jsonData)
}

func GetNewsById(c *fiber.Ctx) error {

	newsID := c.Query("news_id")

	if newsID == "" {
		return c.Status(fiber.StatusBadRequest).SendString("News ID is required")
	}

	// 将字符串转换为 uint
	id, err := strconv.ParseUint(newsID, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid News ID")
	}

	news, err := model.FindNewsByID(config.DB, id)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to find news",
		})
	}
	num := news.Views + 1
	updateResult := config.DB.Model(&news).Updates(map[string]interface{}{"views": num})
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update news views",
		})
	}

	imgs, err := GetNewsImages(news.ImgFolder)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to retrieve images",
		})
	}

	newsResponse := NewsResponse{
		Title:       news.Title,
		MdURL:       news.MdURL,
		Imgs:        imgs,
		Id:          news.ID,
		PublishedAt: news.PublishedAt,
		Views:       num,
	}
	return c.JSON(newsResponse)
}

func Situations1(c *fiber.Ctx) error {
	dir := "public/img/situations/imgs1"

	var imgData []struct {
		URL string `json:"url"`
		Des string `json:"des"`
	}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 检查文件扩展名是否为常见图片格式
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".jpg" || ext == ".png" || ext == ".jpeg" {

			publicPart := ""
			if index := strings.Index(path, "public"); index != -1 {
				publicPart = path[index:]
			}
			fileName := d.Name()
			ext := filepath.Ext(fileName)
			// 去除后缀，返回文件名部分
			result := fileName[:len(fileName)-len(ext)]
			// 拼接字符串
			finalUrl := "https://icit.bjtu.edu.cn/backend/" + publicPart
			imgData = append(imgData, struct {
				URL string `json:"url"`
				Des string `json:"des"`
			}{
				URL: finalUrl,
				Des: result,
			})
		}

		return nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("遍历目录出错: %v", err))
	}

	// 将图片数据转换为JSON格式
	jsonData, err := json.Marshal(imgData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("生成JSON数据出错: %v", err))
	}

	// 设置响应头为JSON类型并返回数据
	c.Set(fiber.HeaderContentType, "application/json")
	return c.Send(jsonData)
}

func Situations2(c *fiber.Ctx) error {
	dir := "public/img/situations/imgs2"

	var imgData []struct {
		URL string `json:"url"`
		Des string `json:"des"`
	}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 检查文件扩展名是否为常见图片格式
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".jpg" || ext == ".png" || ext == ".jpeg" {

			publicPart := ""
			if index := strings.Index(path, "public"); index != -1 {
				publicPart = path[index:]
			}
			fileName := d.Name()
			ext := filepath.Ext(fileName)
			// 去除后缀，返回文件名部分
			result := fileName[:len(fileName)-len(ext)]
			// 拼接字符串
			finalUrl := "https://icit.bjtu.edu.cn/backend/" + publicPart
			imgData = append(imgData, struct {
				URL string `json:"url"`
				Des string `json:"des"`
			}{
				URL: finalUrl,
				Des: result,
			})
		}

		return nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("遍历目录出错: %v", err))
	}

	// 将图片数据转换为JSON格式
	jsonData, err := json.Marshal(imgData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("生成JSON数据出错: %v", err))
	}

	// 设置响应头为JSON类型并返回数据
	c.Set(fiber.HeaderContentType, "application/json")
	return c.Send(jsonData)
}
func Situations3(c *fiber.Ctx) error {
	dir := "public/img/situations/imgs3"

	var imgData []struct {
		URL string `json:"url"`
		Des string `json:"des"`
	}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 检查文件扩展名是否为常见图片格式
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".jpg" || ext == ".png" || ext == ".jpeg" {

			publicPart := ""
			if index := strings.Index(path, "public"); index != -1 {
				publicPart = path[index:]
			}
			fileName := d.Name()
			ext := filepath.Ext(fileName)
			// 去除后缀，返回文件名部分
			result := fileName[:len(fileName)-len(ext)]
			// 拼接字符串
			finalUrl := "https://icit.bjtu.edu.cn/backend/" + publicPart
			imgData = append(imgData, struct {
				URL string `json:"url"`
				Des string `json:"des"`
			}{
				URL: finalUrl,
				Des: result,
			})
		}

		return nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("遍历目录出错: %v", err))
	}

	// 将图片数据转换为JSON格式
	jsonData, err := json.Marshal(imgData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("生成JSON数据出错: %v", err))
	}

	// 设置响应头为JSON类型并返回数据
	c.Set(fiber.HeaderContentType, "application/json")
	return c.Send(jsonData)
}
