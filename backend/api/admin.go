package api

import (
	"backend/config"
	"backend/model"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func UploadIndex(c *fiber.Ctx) error {
	// 获取上传的文件
	file, err := c.FormFile("file")
	folder := c.FormValue("folder")

	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("缺少上传文件")
	}
	folder, err = validatePublicFolder(folder)
	if err != nil {
		return badValidation(c, err)
	}
	if err := validateImageFilename(file.Filename); err != nil {
		return badValidation(c, err)
	}
	if file.Size > maxImageBytes {
		return c.Status(fiber.StatusRequestEntityTooLarge).SendString("图片超过50MB限制")
	}

	// 打开要保存的文件
	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法读取上传文件")
	}
	defer src.Close()

	dstPath, err := resolvePublicPath(filepath.Join(folder, filepath.Base(file.Filename)))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("上传目录或文件名无效")
	}

	// 先确保目标路径的目录存在，如果不存在则创建
	err = os.MkdirAll(filepath.Dir(dstPath), os.ModePerm)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("创建上传目录失败")
	}
	dst, err := os.Create(dstPath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存上传文件失败")
	}
	defer dst.Close()

	// 将上传的文件内容复制到目标文件
	if _, err := io.Copy(dst, src); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存上传文件失败")
	}

	return c.SendString("图片上传成功")
}

func IndexImgs(c *fiber.Ctx) error {
	// 指定要遍历的目录
	folder := c.Query("folder")

	folder, err := validatePublicFolder(folder)
	if err != nil {
		return badValidation(c, err)
	}
	dir, err := resolvePublicPath(folder)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("图片目录无效")
	}

	var imgData []struct {
		Name string `json:"name"`
		Path string `json:"url"`
	}

	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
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
			imgData = append(imgData, struct {
				Name string `json:"name"`
				Path string `json:"url"`
			}{
				Name: d.Name(),
				Path: finalUrl,
			})
		}

		return nil
	})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("遍历图片目录失败")
	}
	if len(imgData) == 0 {
		emptyArray := []interface{}{}

		jsonData, err := json.Marshal(emptyArray)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("生成JSON数据出错: %v", err))
		}

		c.Set(fiber.HeaderContentType, "application/json")
		return c.Send(jsonData)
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

func DelImg(c *fiber.Ctx) error {
	// 从前端获取name参数
	name := c.Query("name")
	folder := c.Query("folder")
	if name == "" {
		return c.Status(fiber.StatusBadRequest).SendString("缺少name参数")
	}
	folder, err := validatePublicFolder(folder)
	if err != nil {
		return badValidation(c, err)
	}
	name, err = validatePublicImagePath("img/"+filepath.Base(name), "图片")
	if err != nil {
		return badValidation(c, err)
	}

	imgPath, err := resolvePublicPath(filepath.Join(folder, filepath.Base(name)))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("图片路径无效")
	}

	// 删除图片文件
	err = os.Remove(imgPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return c.Status(fiber.StatusNotFound).SendString(fmt.Sprintf("图片 %s 不存在", name))
		}
		return c.Status(fiber.StatusInternalServerError).SendString(fmt.Sprintf("删除图片 %s 出错: %v", name, err))
	}

	return c.Status(fiber.StatusOK).SendString(fmt.Sprintf("图片 %s 已成功删除", name))
}

func EditProfile(c *fiber.Ctx) error {
	content := string(c.Context().Request.Body())
	md := c.Query("md")

	if !utf8.ValidString(content) || len(content) > maxMarkdownBytes {
		return c.Status(fiber.StatusBadRequest).SendString("文档内容无效或超过大小限制")
	}
	validatedMD, err := validatePublicAssetPath(md, "文档地址")
	if err != nil {
		return badValidation(c, err)
	}
	mdFilePath, err := resolvePublicPath(validatedMD)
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

	return c.Status(fiber.StatusOK).SendString("内容已成功保存到md文件")
}

func ChangeAvatar(c *fiber.Ctx) error {
	// 获取上传的文件
	file, err := c.FormFile("file")
	path := c.FormValue("img")

	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("缺少上传文件")
	}
	validatedPath, err := validatePublicImagePath(path, "头像地址")
	if err != nil {
		return badValidation(c, err)
	}
	if file.Size > maxImageBytes {
		return c.Status(fiber.StatusRequestEntityTooLarge).SendString("图片超过50MB限制")
	}

	// 打开要保存的文件
	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法读取上传文件")
	}
	defer src.Close()

	dstPath, err := resolvePublicPath(validatedPath)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("图片路径无效")
	}

	// 先确保目标路径的目录存在，如果不存在则创建
	err = os.MkdirAll(filepath.Dir(dstPath), os.ModePerm)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("创建图片目录失败")
	}
	dst, err := os.Create(dstPath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存图片失败")
	}
	defer dst.Close()

	// 将上传的文件内容复制到目标文件
	if _, err := io.Copy(dst, src); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存图片失败")
	}

	return c.SendString("图片上传成功")
}

func DeleTeacher(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}

	err = model.DeleteTeacher(config.DB, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("删除教师记录失败")
	}

	return c.SendString("教师记录删除成功")
}
func EditTeacher(c *fiber.Ctx) error {

	type TeacherData struct {
		Name  string `json:"name"`
		Link  string `json:"link"`
		Rank  int    `json:"rank"`
		ID    uint   `json:"id"`
		Index int    `json:"index"`
	}

	// 读取请求体中的JSON数据
	var teacherData TeacherData
	err := json.Unmarshal(c.Body(), &teacherData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}
	if err := validateRecordID(int64(teacherData.ID)); err != nil {
		return badValidation(c, err)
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

	var teacher model.Teacher
	result := config.DB.Where("id =?", teacherData.ID).First(&teacher)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("未找到对应ID的教师记录")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("查询教师记录失败")
	}

	// 更新教师记录的相关字段
	teacher.Name = name
	teacher.LinkURL = link
	teacher.Rank = teacherData.Rank

	// 执行更新操作
	updateResult := config.DB.Save(&teacher)
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("更新教师记录失败")
	}

	// 将更新后的教师记录转换为JSON格式并返回给客户端（可根据实际需求调整是否返回以及返回的内容）
	updatedTeacherJSON, err := json.Marshal(teacher)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("转换更新后的教师记录为JSON失败: " + err.Error())
	}
	return c.Status(fiber.StatusOK).Send(updatedTeacherJSON)
}

func DeleStudent(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}

	err = model.DeleteStudent(config.DB, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("删除学生记录失败")
	}

	return c.SendString("学生记录删除成功")
}
func EditStudent(c *fiber.Ctx) error {

	type StudentData struct {
		Name     string `json:"name"`
		Category string `json:"category"`
		Grade    int    `json:"grade"`
		ID       int    `json:"id"`
		Index    int    `json:"index"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}
	if err := validateRecordID(int64(studentData.ID)); err != nil {
		return badValidation(c, err)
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

	var student model.Student
	result := config.DB.Where("id =?", studentData.ID).First(&student)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("未找到对应ID的教师记录")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("查询学生记录失败")
	}

	// 更新教师记录的相关字段
	student.Name = name
	student.Category = category
	student.Grade = studentData.Grade

	// 执行更新操作
	updateResult := config.DB.Save(&student)
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("更新学生记录失败")
	}

	// 将更新后的教师记录转换为JSON格式并返回给客户端（可根据实际需求调整是否返回以及返回的内容）
	updatedTeacherJSON, err := json.Marshal(student)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("转换更新后的教师记录为JSON失败: " + err.Error())
	}
	return c.Status(fiber.StatusOK).Send(updatedTeacherJSON)
}

func DeleGradua(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}

	err = model.DeleteGradua(config.DB, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("删除毕业生记录失败")
	}

	return c.SendString("学生记录删除成功")
}
func EditGradua(c *fiber.Ctx) error {

	type StudentData struct {
		Name     string `json:"name"`
		Category string `json:"category"`
		Grade    string `json:"grade"`
		ID       int    `json:"id"`
		Index    int    `json:"index"`
		Work     string `json:"work"`
		Major    string `json:"major"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}
	if err := validateRecordID(int64(studentData.ID)); err != nil {
		return badValidation(c, err)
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
	work, err := optionalText(studentData.Work, "毕业去向", 100)
	if err != nil {
		return badValidation(c, err)
	}
	major, err := optionalText(studentData.Major, "专业", 100)
	if err != nil {
		return badValidation(c, err)
	}

	var student model.Gradua
	result := config.DB.Where("id =?", studentData.ID).First(&student)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("未找到对应ID的教师记录")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("查询毕业生记录失败")
	}

	// 更新教师记录的相关字段
	student.Work = work
	student.Major = major
	student.Name = name
	student.Grade = grade
	student.Category = category

	// 执行更新操作
	updateResult := config.DB.Save(&student)
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("更新毕业生记录失败")
	}

	// 将更新后的教师记录转换为JSON格式并返回给客户端（可根据实际需求调整是否返回以及返回的内容）
	updatedTeacherJSON, err := json.Marshal(student)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("转换更新后的教师记录为JSON失败: " + err.Error())
	}
	return c.Status(fiber.StatusOK).Send(updatedTeacherJSON)
}

func DeleAward(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}

	err = model.DeleAward(config.DB, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("删除荣誉记录失败")
	}

	return c.SendString("教师记录删除成功")
}
func EditAward(c *fiber.Ctx) error {

	type TeacherData struct {
		Name  string `json:"name"`
		Rank  int    `json:"rank"`
		ID    uint   `json:"id"`
		Index int    `json:"index"`
	}

	// 读取请求体中的JSON数据
	var teacherData TeacherData
	err := json.Unmarshal(c.Body(), &teacherData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}
	if err := validateRecordID(int64(teacherData.ID)); err != nil {
		return badValidation(c, err)
	}
	name, err := requiredText(teacherData.Name, "荣誉名称", 100)
	if err != nil {
		return badValidation(c, err)
	}
	if err := validateRank(teacherData.Rank); err != nil {
		return badValidation(c, err)
	}

	var teacher model.Award
	result := config.DB.Where("id =?", teacherData.ID).First(&teacher)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("未找到对应ID的教师记录")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("查询荣誉记录失败")
	}

	// 更新教师记录的相关字段
	teacher.Name = name

	teacher.Rank = teacherData.Rank

	// 执行更新操作
	updateResult := config.DB.Save(&teacher)
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("更新荣誉记录失败")
	}

	// 将更新后的教师记录转换为JSON格式并返回给客户端（可根据实际需求调整是否返回以及返回的内容）
	updatedTeacherJSON, err := json.Marshal(teacher)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("转换更新后的教师记录为JSON失败: " + err.Error())
	}
	return c.Status(fiber.StatusOK).Send(updatedTeacherJSON)
}

func DeleProject(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}

	err = model.DeleProject(config.DB, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("删除项目记录失败")
	}

	return c.SendString("学生记录删除成功")
}
func EditProject(c *fiber.Ctx) error {

	type StudentData struct {
		Name   string `json:"name"`
		Time   string `json:"time"`
		Source string `json:"source"`
		ID     int    `json:"id"`
		Index  int    `json:"index"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}
	if err := validateRecordID(int64(studentData.ID)); err != nil {
		return badValidation(c, err)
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
	result := config.DB.Where("id =?", studentData.ID).First(&student)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("未找到对应ID的教师记录")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("查询项目记录失败")
	}

	// 更新教师记录的相关字段
	student.Time = projectTime
	student.Source = source
	student.Name = name

	// 执行更新操作
	updateResult := config.DB.Save(&student)
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("更新项目记录失败")
	}

	// 将更新后的教师记录转换为JSON格式并返回给客户端（可根据实际需求调整是否返回以及返回的内容）
	updatedTeacherJSON, err := json.Marshal(student)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("转换更新后的教师记录为JSON失败: " + err.Error())
	}
	return c.Status(fiber.StatusOK).Send(updatedTeacherJSON)
}

func DeleComposition(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}

	err = model.DeleComposition(config.DB, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("删除竞赛记录失败")
	}

	return c.SendString("学生记录删除成功")
}
func EditComposition(c *fiber.Ctx) error {

	type StudentData struct {
		Name    string `json:"name"`
		Time    string `json:"time"`
		Teacher string `json:"teacher"`
		Award   string `json:"award"`
		ID      int    `json:"id"`
		Index   int    `json:"index"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}
	if err := validateRecordID(int64(studentData.ID)); err != nil {
		return badValidation(c, err)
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
	result := config.DB.Where("id =?", studentData.ID).First(&student)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("未找到对应ID的教师记录")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("查询竞赛记录失败")
	}

	// 更新教师记录的相关字段
	student.Time = eventTime
	student.Teacher = teacher
	student.Name = name
	student.Award = award

	// 执行更新操作
	updateResult := config.DB.Save(&student)
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("更新竞赛记录失败")
	}

	// 将更新后的教师记录转换为JSON格式并返回给客户端（可根据实际需求调整是否返回以及返回的内容）
	updatedTeacherJSON, err := json.Marshal(student)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("转换更新后的教师记录为JSON失败: " + err.Error())
	}
	return c.Status(fiber.StatusOK).Send(updatedTeacherJSON)
}

func DeleTeachAward(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}

	err = model.DeleTeachAward(config.DB, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("删除教学成果记录失败")
	}

	return c.SendString("学生记录删除成功")
}
func EditTeachAward(c *fiber.Ctx) error {

	type StudentData struct {
		Name  string `json:"name"`
		Time  string `json:"time"`
		Grade string `json:"grade"`
		Man   string `json:"man"`
		Level string `json:"level"`
		Rank  int    `json:"rank"`
		ID    int    `json:"id"`
		Index int    `json:"index"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}
	if err := validateRecordID(int64(studentData.ID)); err != nil {
		return badValidation(c, err)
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
	result := config.DB.Where("id =?", studentData.ID).First(&student)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("未找到对应ID的教师记录")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("查询教学成果记录失败")
	}

	// 更新教师记录的相关字段
	student.Time = awardTime
	student.Grade = grade
	student.Name = name
	student.Level = level
	student.Man = man
	student.Rank = studentData.Rank

	// 执行更新操作
	updateResult := config.DB.Save(&student)
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("更新教学成果记录失败")
	}

	// 将更新后的教师记录转换为JSON格式并返回给客户端（可根据实际需求调整是否返回以及返回的内容）
	updatedTeacherJSON, err := json.Marshal(student)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("转换更新后的教师记录为JSON失败: " + err.Error())
	}
	return c.Status(fiber.StatusOK).Send(updatedTeacherJSON)
}

func DeleNews(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}

	err = model.DeleteNews(config.DB, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("删除新闻记录失败")
	}

	return c.SendString("学生记录删除成功")
}
func EditNews(c *fiber.Ctx) error {

	type StudentData struct {
		Abstract string `json:"abstract"`
		Title    string `json:"title"`
		ID       int    `json:"id"`
		Index    int    `json:"index"`
	}

	// 读取请求体中的JSON数据
	var studentData StudentData
	err := json.Unmarshal(c.Body(), &studentData)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}
	if err := validateRecordID(int64(studentData.ID)); err != nil {
		return badValidation(c, err)
	}
	title, err := requiredText(studentData.Title, "新闻标题", 255)
	if err != nil {
		return badValidation(c, err)
	}
	abstract, err := requiredText(studentData.Abstract, "新闻摘要", 255)
	if err != nil {
		return badValidation(c, err)
	}

	var student model.News
	result := config.DB.Where("id =?", studentData.ID).First(&student)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return c.Status(fiber.StatusNotFound).SendString("未找到对应ID的教师记录")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("查询新闻记录失败")
	}

	// 更新教师记录的相关字段
	student.Title = title
	student.Abstract = abstract

	// 执行更新操作
	updateResult := config.DB.Save(&student)
	if updateResult.Error != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("更新新闻记录失败")
	}

	// 将更新后的教师记录转换为JSON格式并返回给客户端（可根据实际需求调整是否返回以及返回的内容）
	updatedTeacherJSON, err := json.Marshal(student)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("转换更新后的教师记录为JSON失败: " + err.Error())
	}
	return c.Status(fiber.StatusOK).Send(updatedTeacherJSON)
}

func Mkdir(c *fiber.Ctx) error {
	folder := c.Query("folder")
	folder, err := validatePublicFolder(folder)
	if err != nil {
		return badValidation(c, err)
	}
	dstPath, err := resolvePublicPath(folder)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("目录路径无效")
	}
	err = os.MkdirAll(dstPath, 0755)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("创建目录失败")
	}

	return nil
}

func Login(c *fiber.Ctx) error {
	type User struct {
		UserName string `json:"username"`
		Password string `json:"password"`
	}

	// 读取请求体中的JSON数据
	var user User
	err := json.Unmarshal(c.Body(), &user)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法正确解析JSON数据")
	}

	expectedUsername, expectedPassword, err := configuredAdminCredentials()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "authentication is not configured",
		})
	}
	usernameMatches := constantTimeEqual(user.UserName, expectedUsername)
	passwordMatches := constantTimeEqual(user.Password, expectedPassword)
	if !usernameMatches || !passwordMatches {
		return c.SendStatus(fiber.StatusUnauthorized)
	}

	token, expiresAt, err := signAdminToken(user.UserName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create session",
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     adminSessionCookie,
		Value:    token,
		Path:     "/backend",
		Expires:  expiresAt,
		MaxAge:   int(adminSessionTTL.Seconds()),
		Secure:   true,
		HTTPOnly: true,
		SameSite: "Strict",
	})
	return c.JSON(fiber.Map{
		"accessToken": token,
	})
}

func Docx(c *fiber.Ctx) error {
	// 获取上传的文件
	file, err := c.FormFile("file")
	folder := c.FormValue("id")

	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("缺少上传文件")
	}
	if folder == "" || len(folder) > 20 {
		return c.Status(fiber.StatusBadRequest).SendString("文档编号无效")
	}
	for _, char := range folder {
		if char < '0' || char > '9' {
			return c.Status(fiber.StatusBadRequest).SendString("文档编号无效")
		}
	}
	if err := validateDocxFilename(file.Filename); err != nil {
		return badValidation(c, err)
	}
	if file.Size > maxDocxBytes {
		return c.Status(fiber.StatusRequestEntityTooLarge).SendString("文档超过100MB限制")
	}

	// 打开要保存的文件
	src, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("无法读取上传文件")
	}
	defer src.Close()

	dstPath, err := resolvePublicPath(filepath.Join("md", "news", filepath.Base(folder)+".docx"))
	if err != nil || folder == "" {
		return c.Status(fiber.StatusBadRequest).SendString("文档编号无效")
	}

	// 先确保目标路径的目录存在，如果不存在则创建
	err = os.MkdirAll(filepath.Dir(dstPath), os.ModePerm)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("创建文档目录失败")
	}
	dst, err := os.Create(dstPath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存文档失败")
	}
	defer dst.Close()

	// 将上传的文件内容复制到目标文件
	if _, err := io.Copy(dst, src); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("保存文档失败")
	}

	return c.SendString("docx上传成功")
}
