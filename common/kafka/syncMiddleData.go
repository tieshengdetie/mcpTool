package kafka

import (
	"context"
	"dreamEbagCommand/common/kafka/kafkaStruct"
	"dreamEbagCommand/service"
	"fmt"
	"github.com/goccy/go-json"
	"github.com/segmentio/kafka-go"
	"log"
)

type syncMiddleData struct{}

const (
	OrganizationSchool        = "t_organization_school"
	OrganizationSchoolInfo    = "t_organization_school_info"
	Person                    = "t_person"
	SchoolClass               = "t_school_class"
	OrganizationPersonContact = "t_organization_person_contact"
	SchoolClassStudentContact = "t_school_class_student_contact"
	SchoolClassTeacherContact = "t_school_class_teacher_contact"
	SyncExternalData          = "sync_external_data"
)

func (h *syncMiddleData) HandleMessage(msg kafka.Message) {
	fmt.Printf("----开始消费---- \n")
	fmt.Printf("接收到的消息: %s \n", string(msg.Value))
	// 在这里处理业务逻辑
	var commonResp = kafkaStruct.CommonResp{}
	var err error
	err = json.Unmarshal(msg.Value, &commonResp)
	if err != nil {
		log.Printf("解析消息出错%s \n", err)
	}
	var ctx = context.Background()
	var syncService = service.SyncMiddleDataService{}
	switch commonResp.Table {
	case OrganizationSchool:
		{
			err = syncService.SyncSchool(ctx, msg.Value)
			if err != nil {
				log.Printf("处理%s数据出错%s \n", OrganizationSchool, err)
			}
		}
	case SchoolClass:
		{
			err = syncService.SyncClass(ctx, msg.Value)
			if err != nil {
				log.Printf("处理%s数据出错%s \n", SchoolClass, err)
			}
		}
	case Person:
		{
			err = syncService.SyncPerson(ctx, msg.Value)
			if err != nil {
				log.Printf("处理%s数据出错%s \n", Person, err)
				return
			}
		}
	case SchoolClassStudentContact:
		{
		}
	case SchoolClassTeacherContact:
		{
		}

	}
	fmt.Printf("----消费完毕----\r\n")
}

func init() {
	RegisterHandler("example", &syncMiddleData{}, "example")
}
