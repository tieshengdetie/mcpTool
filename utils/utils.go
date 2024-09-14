package utils

import (
	"crypto/rand"
	"dreamEbagCommand/common/sendHttp/types"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"

	"go.mongodb.org/mongo-driver/bson"
)

// If 模拟三元运算
func If(condition bool, trueVal, falseVal interface{}) interface{} {
	if condition {
		return trueVal
	}
	return falseVal
}

func camelToSnake(s string) string {
	var result []rune
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			result = append(result, '_')
		}
		result = append(result, unicode.ToLower(r))
	}
	return string(result)
}

func ConvertMapKeysToSnakeCaseArray(arr []bson.M) []bson.M {
	var results []bson.M
	for _, item := range arr {
		results = append(results, ConvertMapKeysToSnakeCase(item))
	}
	return results
}

func ConvertMapKeysToSnakeCase(m bson.M) bson.M {
	newMap := make(bson.M)
	for k, v := range m {
		newKey := camelToSnake(k)
		switch vType := v.(type) {
		case bson.M:
			newMap[newKey] = ConvertMapKeysToSnakeCase(vType)
		case []interface{}:
			newArray := make([]interface{}, len(vType))
			for i, item := range vType {
				if itemMap, ok := item.(bson.M); ok {
					newArray[i] = ConvertMapKeysToSnakeCase(itemMap)
				} else {
					newArray[i] = item
				}
			}
			newMap[newKey] = newArray
		default:
			newMap[newKey] = v
		}
	}
	return newMap
}

func IsEmptyMap(data interface{}) bool {
	if data == nil {
		return false
	}
	// 将 data 断言为 map[string]interface{}
	m, ok := data.(map[string]interface{})
	if !ok {
		return false
	}
	// 检查 map 是否为空
	return len(m) == 0
}

func PrintStructToJson(params interface{}) {
	var byteData []byte
	byteData, _ = json.Marshal(&params)
	fmt.Printf("%+v\n", string(byteData))
}

// Int64SliceToStringSlice 将 []int64 转换为 []string
func Int64SliceToStringSlice(slice []int64) []string {
	strSlice := make([]string, len(slice))
	for i, num := range slice {
		strSlice[i] = strconv.FormatInt(num, 10)
	}
	return strSlice
}

// StringToInt64Slice 将逗号分隔的字符串转换为 []int64
func StringToInt64Slice(s string) ([]int64, error) {
	if s == "" {
		return []int64{}, nil
	}
	strSlice := strings.Split(s, ",")
	int64Slice := make([]int64, len(strSlice))
	for i, str := range strSlice {
		num, err := strconv.ParseInt(str, 10, 64)
		if err != nil {
			return nil, err
		}
		int64Slice[i] = num
	}
	return int64Slice, nil
}

// GenerateUniqueNumericID 生成不重复的数字字符串
func GenerateUniqueNumericID(length int) (string, error) {
	const digits = "0123456789"
	id := make([]byte, length)
	for i := range id {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		id[i] = digits[num.Int64()]
	}
	return string(id), nil
}
func Round(num float64, places int) float64 {
	factor := math.Pow(10, float64(places))
	return math.Round(num*factor) / factor
}

// Contains 判断切片中是否包含某一元素
func Contains[T comparable](slice []T, element T) bool {
	for _, v := range slice {
		if v == element {
			return true
		}
	}
	return false
}

// MergeSlices 合并多个切片
func MergeSlices[T any](slices ...[]T) []T {
	var mergedSlice []T
	for _, slice := range slices {
		mergedSlice = append(mergedSlice, slice...)
	}
	return mergedSlice
}

// StructToBsonM 将结构体转换为 bson.M
func StructToBsonM(question types.QuestionList) bson.M {
	data, err := bson.Marshal(question)
	if err != nil {
		log.Fatalf("Error marshalling question: %v", err)
	}
	var result bson.M
	err = bson.Unmarshal(data, &result)
	if err != nil {
		log.Fatalf("Error unmarshalling question to bson.M: %v", err)
	}
	return result
}
