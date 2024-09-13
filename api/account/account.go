package account

import (
	"dreamEbagCommand/api/account/dto"
	"dreamEbagCommand/api/account/vo"
	"dreamEbagCommand/common/rpc"
	"dreamEbagCommand/dao/sync_dao"
	"dreamEbagCommand/enum"
	"dreamEbagCommand/model"
	"dreamEbagCommand/model/sync_model"
	"dreamEbagCommand/proto/account"
	"dreamEbagCommand/service"
	"dreamEbagCommand/share"
	"dreamEbagCommand/utils"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"gorm.io/gorm"
)

type IAccount interface {
	CreateAccountApi(ctx *gin.Context)                // 用户注册
	LoginAccountApi(ctx *gin.Context)                 // 用户名和密码登录
	DeleteAccountByIdApi(ctx *gin.Context)            // 根据id删除数据
	ModifyPasswordByIdApi(ctx *gin.Context)           // 根据id修改密码
	UpdateCurrentAccountPasswordApi(ctx *gin.Context) // 修改当前账号密码
	UpdateStatusByIdApi(ctx *gin.Context)             // 根据id修改状态
	GetAccountByIdApi(ctx *gin.Context)               //根据id查询数据
	GetAccountPageApi(ctx *gin.Context)               // 分页获取数据
	GetTestApi(ctx *gin.Context)                      //测试
}

type Account struct{}

// CreateAccountApi 创建账号
func (a Account) CreateAccountApi(ctx *gin.Context) {
	var createAccountDto dto.CreateAccountDto
	if err := ctx.ShouldBindJSON(&createAccountDto); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	// 1.判断两次密码是否一致
	if createAccountDto.Password != createAccountDto.ConfirmPassword {
		utils.Fail(ctx, "两次密码不一致")
		return
	}
	var queryAccountBuilder = sync_dao.AccountEntity.WithContext(ctx)
	// 2.判断账号是否已经存在
	if result, err := queryAccountBuilder.Where(sync_dao.AccountEntity.Username.Eq(createAccountDto.Username)).
		Select(sync_dao.AccountEntity.ID, sync_dao.AccountEntity.Username).First(); err != gorm.ErrRecordNotFound {
		utils.Fail(ctx, fmt.Sprintf("%s已经存在,不能重复创建", result.Username))
		return
	}
	// 3.对密码加密
	salt := utils.RandomString(utils.GetRandomNum(5, 10))
	password, err := utils.MakePassword(createAccountDto.Password, salt)
	if err != nil {
		utils.Fail(ctx, "创建账号失败")
		return
	}
	if result := queryAccountBuilder.Select(sync_dao.AccountEntity.Username, sync_dao.AccountEntity.Password, sync_dao.AccountEntity.Salt,
		sync_dao.AccountEntity.Status, sync_dao.AccountEntity.IsAdmin).
		Create(&sync_model.AccountEntity{
			Username: createAccountDto.Username,
			Password: password,
			Salt:     salt,
			Status:   enum.Normal,
			IsAdmin:  enum.NormalAccount,
		}); result != nil {
		utils.Fail(ctx, "创建失败")
		return
	}
	utils.Success(ctx, "创建成功")
	return
}

// LoginAccountApi 用户名和密码登录
func (a Account) LoginAccountApi(ctx *gin.Context) {
	var accountDto dto.AccountDto
	if err := ctx.ShouldBindJSON(&accountDto); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	// 根据账号查询数据
	var queryAccountBuilder = sync_dao.AccountEntity.WithContext(ctx)
	if result, err := queryAccountBuilder.Where(sync_dao.AccountEntity.Username.Eq(accountDto.Username)).First(); err == gorm.ErrRecordNotFound {
		utils.Fail(ctx, "账号或密码错误")
		return
	} else {
		if result.Status == enum.Forbid {
			utils.Fail(ctx, "当前账号已经被禁用,请联系管理员")
			return
		}
		isValid, err1 := utils.CheckPassword(result.Password, accountDto.Password, result.Salt)
		if err1 != nil || !isValid {
			utils.Fail(ctx, "账号或密码错误")
			return
		}
		// 3.生产token返回给前端
		hmacUser := utils.HmacUser{
			AccountId: result.ID,
			Username:  result.Username,
		}
		token, err := utils.GenerateToken(hmacUser)
		if err != nil {
			utils.Fail(ctx, "账号或密码错误")
			return
		}
		// 更新账号
		if _, err := queryAccountBuilder.Where(sync_dao.AccountEntity.ID.Eq(result.ID)).
			Select(sync_dao.AccountEntity.ExpireTime, sync_dao.AccountEntity.Token, sync_dao.AccountEntity.LastLoginDate, sync_dao.AccountEntity.LastLoginIP).
			Updates(&sync_model.AccountEntity{
				Token:         token,
				ExpireTime:    model.LocalTime{Time: time.Now().Add(7 * time.Hour * 24)},
				LastLoginDate: model.LocalTime{Time: time.Now()},
				LastLoginIP:   ctx.ClientIP(), //最后登录id
			}); err != nil {
			utils.Fail(ctx, "账号或密码错误")
			return
		}
		utils.Success(ctx, vo.LoginVo{
			AccountVo: vo.AccountVo{
				ID:            result.ID,
				CreatedAt:     result.CreatedAt,
				UpdatedAt:     result.UpdatedAt,
				Username:      result.Username, // 用户名
				Name:          result.Name,     // 真实姓名
				Mobile:        result.Mobile,   // 手机号码
				Email:         result.Email,    // 邮箱地址
				Avatar:        result.Avatar,   // 用户头像
				IsAdmin:       result.IsAdmin,  // 是否为超级管理员:0否,1是
				Status:        result.Status,   // 状态1是正常,0是禁用
				LastLoginDate: model.LocalTime{Time: time.Now()},
				LastLoginIP:   result.LastLoginIP,
			},
			Token: token,
		})
		return
	}
}

// DeleteAccountByIdApi 根据id删除数据
func (a Account) DeleteAccountByIdApi(ctx *gin.Context) {
	id := ctx.Param("id")
	idInt, _ := strconv.ParseInt(id, 10, 64)
	var queryAccountBuilder = sync_dao.AccountEntity.WithContext(ctx)
	// 1.判断超级管理员不能删除
	accountData, err := queryAccountBuilder.Where(sync_dao.AccountEntity.ID.Eq(idInt)).First()
	if err != nil {
		utils.Fail(ctx, "删除失败")
		return
	}
	if accountData.IsAdmin == enum.AdminAccount {
		utils.Fail(ctx, "超级管理员不能被删除")
		return
	}
	// 2.判断不能自己删除自己
	if accountData.ID == idInt {
		utils.Fail(ctx, "自己不能删除自己")
		return
	}
	if _, err := queryAccountBuilder.Where(sync_dao.AccountEntity.ID.Eq(idInt)).Delete(); err == nil {
		utils.Success(ctx, "删除成功")
		return
	} else {
		utils.Fail(ctx, "删除失败")
		return
	}
}

// ModifyPasswordByIdApi 根据id修改密码
func (a Account) ModifyPasswordByIdApi(ctx *gin.Context) {
	var modifyAccountPassword dto.ModifyAccountPassword
	if err := ctx.ShouldBindJSON(&modifyAccountPassword); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	if modifyAccountPassword.Password != modifyAccountPassword.ConfirmPassword {
		utils.Fail(ctx, "两次密码不一致")
		return
	}
	id := ctx.Param("id")
	idInt, _ := strconv.ParseInt(id, 10, 64)
	salt := utils.RandomString(utils.GetRandomNum(5, 10))
	password, err := utils.MakePassword(modifyAccountPassword.Password, salt)
	if err != nil {
		utils.Fail(ctx, "修改密码失败")
		return
	}
	var queryAccountBuilder = sync_dao.AccountEntity.WithContext(ctx)
	if _, err := queryAccountBuilder.Where(sync_dao.AccountEntity.ID.Eq(idInt)).
		Select(sync_dao.AccountEntity.Password, sync_dao.AccountEntity.Salt).
		Updates(&sync_model.AccountEntity{
			Password: password,
			Salt:     salt,
		}); err != nil {
		utils.Fail(ctx, "修改密码失败")
		return
	}
	utils.Success(ctx, "修改密码成功")
	return
}

// UpdateCurrentAccountPasswordApi 修改当前账号密码
func (a Account) UpdateCurrentAccountPasswordApi(ctx *gin.Context) {
	accountId := ctx.GetInt64("accountId")
	var modifyCurrentPassword dto.ModifyCurrentPassword
	if err := ctx.ShouldBindJSON(&modifyCurrentPassword); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}
	if modifyCurrentPassword.NewPassword != modifyCurrentPassword.ConfirmPassword {
		utils.Fail(ctx, "两次密码不一致")
		return
	}
	var queryAccountBuilder = sync_dao.AccountEntity.WithContext(ctx)
	accountData, err := queryAccountBuilder.Select(sync_dao.AccountEntity.Password, sync_dao.AccountEntity.Salt).Where(sync_dao.AccountEntity.ID.Eq(accountId)).First()
	if err != nil {
		utils.Fail(ctx, "修改密码失败")
		return
	}
	isValid, err1 := utils.CheckPassword(accountData.Password, modifyCurrentPassword.Password, accountData.Salt)
	if err1 != nil {
		utils.Fail(ctx, "修改密码失败")
		return
	}
	if !isValid {
		utils.Fail(ctx, "旧密码错误")
		return
	}
	salt := utils.RandomString(utils.GetRandomNum(5, 10))
	password, err2 := utils.MakePassword(modifyCurrentPassword.NewPassword, salt)
	if err2 != nil {
		utils.Fail(ctx, "修改密码失败")
		return
	}
	if _, err := queryAccountBuilder.Where(sync_dao.AccountEntity.ID.Eq(accountId)).
		Select(sync_dao.AccountEntity.Password, sync_dao.AccountEntity.Salt).
		Updates(&sync_model.AccountEntity{
			Password: password,
			Salt:     salt,
		}); err != nil {
		utils.Fail(ctx, "修改密码失败")
		return
	}
	utils.Success(ctx, "修改密码成功")
	return
}

// UpdateStatusByIdApi 根据id修改状态
func (a Account) UpdateStatusByIdApi(ctx *gin.Context) {
	id := ctx.Param("id")
	idInt := cast.ToInt64(id)
	var queryAccountBuilder = sync_dao.AccountEntity.WithContext(ctx)
	accountData, err := queryAccountBuilder.Where(sync_dao.AccountEntity.ID.Eq(idInt)).Select(sync_dao.AccountEntity.Status).First()
	if err != nil {
		utils.Fail(ctx, "修改状态失败")
		return
	}
	status := 0
	if accountData.Status == enum.Forbid {
		status = enum.Normal
	} else {
		status = enum.Forbid
	}
	if _, err1 := queryAccountBuilder.Where(sync_dao.AccountEntity.ID.Eq(idInt)).Updates(map[string]interface{}{
		"status": status,
	}); err1 != nil {
		utils.Fail(ctx, "更新失败")
		return
	}
	utils.Success(ctx, "更新成功")
	return
}

// GetAccountByIdApi 根据id查询数据
func (a Account) GetAccountByIdApi(ctx *gin.Context) {
	id := ctx.Param("id")
	idInt := cast.ToInt64(id)
	var queryAccountBuilder = sync_dao.AccountEntity.WithContext(ctx)
	accountData, err := queryAccountBuilder.Where(sync_dao.AccountEntity.ID.Eq(idInt)).Omit(sync_dao.AccountEntity.Password).First()
	if err != nil {
		utils.Fail(ctx, "查询失败")
		return
	}
	address := utils.GetIpToAddress(accountData.LastLoginIP)
	var resultData = vo.AccountVo{}
	_ = utils.CopyProperties(&resultData, accountData)
	fmt.Println(utils.MapToJson(resultData), "拷贝后数据")
	resultData.LastLoginCountry = address.Country   // 最后登录国家
	resultData.LastLoginProvince = address.Province // 最后登录省份
	resultData.LastLoginCity = address.City         // 最后登录城市
	utils.Success(ctx, resultData)
	return
}

// GetAccountPageApi 分页获取数据
func (a Account) GetAccountPageApi(ctx *gin.Context) {
	username := ctx.DefaultQuery("username", "")
	status := ctx.DefaultQuery("status", "")
	fmt.Println(ctx.Request.URL.Query(), "11111")
	queryAccountBuilder := sync_dao.AccountEntity.WithContext(ctx)
	if username != "" {
		queryAccountBuilder = queryAccountBuilder.Where(sync_dao.AccountEntity.Username.Like("%" + username + "%"))
	}
	if status != "" {
		statusInt := cast.ToInt64(status)
		queryAccountBuilder = queryAccountBuilder.Where(sync_dao.AccountEntity.Status.Eq(statusInt))
	}
	var accountList = make([]vo.AccountVo, 0)
	total, _ := queryAccountBuilder.Count()
	accountDataList, _ := queryAccountBuilder.Omit(sync_dao.AccountEntity.Password).Scopes(utils.Paginate(ctx.Request)).Find()

	for _, item := range accountDataList {
		address := utils.GetIpToAddress(item.LastLoginIP)
		var resultData = vo.AccountVo{}
		_ = utils.CopyProperties(&resultData, item)
		fmt.Println(utils.MapToJson(resultData), "拷贝后数据")
		resultData.LastLoginCountry = address.Country   // 最后登录国家
		resultData.LastLoginProvince = address.Province // 最后登录省份
		resultData.LastLoginCity = address.City         // 最后登录城市
		accountList = append(accountList, resultData)
	}
	utils.Success(ctx, share.PageDataVo{
		Data:  accountList,
		Total: total,
	})
	return
}

func (a Account) GetTestApi(ctx *gin.Context) {
	//test1Entity, _ := dao.Test1Entity.WithContext(ctx).First()
	//dao.Test1Entity.WithContext(ctx).Where(dao.Test1Entity.ID.Eq(1)).Updates(&model.Test1Entity{
	//	Username: "你好",
	//})
	//utils.Success(ctx, "成功")
	//return
	response, _ := rpc.UserServiceRpcClient.Login(ctx, &account.LoginRequest{
		Username: "zhao",
		Password: "jinsheng",
	})

	accountService := service.AccountService{}
	// 获取参数
	num := accountService.GetInfo()
	fmt.Println(num)

	fmt.Println(response)

}
func NewAccount() IAccount {
	return Account{}
}
