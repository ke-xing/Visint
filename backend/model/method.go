package model

import "gorm.io/gorm"

func CreateTeacher(db *gorm.DB, teacher *Teacher) error {
	return db.Create(teacher).Error
}

func CreateNews(db *gorm.DB, news *News) error {
	return db.Create(news).Error
}

func CreateStudent(db *gorm.DB, student *Student) error {
	return db.Create(student).Error
}

func CreateAward(db *gorm.DB, award *Award) error {
	return db.Create(award).Error
}

func CreateTeachAward(db *gorm.DB, award *TeachAward) error {
	return db.Create(award).Error
}

func CreateProject(db *gorm.DB, award *Project) error {
	return db.Create(award).Error
}

func CreateGradua(db *gorm.DB, gradua *Gradua) error {
	return db.Create(gradua).Error
}

func CreateComposition(db *gorm.DB, gradua *Composition) error {
	return db.Create(gradua).Error
}

func DeleteTeacher(db *gorm.DB, id uint) error {
	return db.Delete(&Teacher{}, id).Error
}

func DeleAward(db *gorm.DB, id uint) error {
	return db.Delete(&Award{}, id).Error
}
func DeleProject(db *gorm.DB, id uint) error {
	return db.Delete(&Project{}, id).Error
}

func DeleComposition(db *gorm.DB, id uint) error {
	return db.Delete(&Composition{}, id).Error
}

func DeleTeachAward(db *gorm.DB, id uint) error {
	return db.Delete(&TeachAward{}, id).Error
}

func DeleteNews(db *gorm.DB, id uint) error {
	return db.Delete(&News{}, id).Error
}

func DeleteStudent(db *gorm.DB, id uint) error {
	return db.Delete(&Student{}, id).Error
}

func DeleteGradua(db *gorm.DB, id uint) error {
	return db.Delete(&Gradua{}, id).Error
}

func GetAllTeachers(db *gorm.DB) ([]Teacher, error) {
	var teachers []Teacher
	result := db.Find(&teachers)

	if result.Error != nil {
		return nil, result.Error
	}

	return teachers, nil
}

func GetAllStudents(db *gorm.DB) ([]Student, error) {
	var students []Student
	result := db.Find(&students)

	if result.Error != nil {
		return nil, result.Error
	}

	return students, nil
}

func GetAllNews(db *gorm.DB) ([]News, error) {
	var news []News
	result := db.Find(&news)

	if result.Error != nil {
		return nil, result.Error
	}

	return news, nil
}

func GetAllAwards(db *gorm.DB) ([]Award, error) {
	var awards []Award
	result := db.Find(&awards)

	if result.Error != nil {
		return nil, result.Error
	}

	return awards, nil
}

func GetAllGradua(db *gorm.DB) ([]Gradua, error) {
	var graduas []Gradua
	result := db.Find(&graduas)

	if result.Error != nil {
		return nil, result.Error
	}

	return graduas, nil
}

func GetAllComposition(db *gorm.DB) ([]Composition, error) {
	var graduas []Composition
	result := db.Find(&graduas)

	if result.Error != nil {
		return nil, result.Error
	}

	return graduas, nil
}

func GetAllTeachAward(db *gorm.DB) ([]TeachAward, error) {
	var awards []TeachAward
	result := db.Find(&awards)

	if result.Error != nil {
		return nil, result.Error
	}

	return awards, nil
}

func GetAllProjects(db *gorm.DB) ([]Project, error) {
	var awards []Project
	result := db.Find(&awards)

	if result.Error != nil {
		return nil, result.Error
	}

	return awards, nil
}

func FindTeacherByID(db *gorm.DB, id uint) (Teacher, error) {
	var teacher Teacher
	result := db.First(&teacher, id)
	return teacher, result.Error
}

func FindNewsByID(db *gorm.DB, id uint64) (News, error) {
	var news News
	result := db.First(&news, id)
	return news, result.Error
}

func FindStudentByID(db *gorm.DB, id uint) (Student, error) {
	var student Student
	result := db.First(&student, id)
	return student, result.Error
}

func UpdateTeacher(db *gorm.DB, teacher *Teacher) error {
	return db.Save(teacher).Error
}

func UpdateNews(db *gorm.DB, news *News) error {
	return db.Save(news).Error
}

func UpdateStudent(db *gorm.DB, student *Student) error {
	return db.Save(student).Error
}
