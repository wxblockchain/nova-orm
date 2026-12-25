package plugin

import (
	"reflect"

	"github.com/china-wanxiang-blockchain/nova-log/pkg/nlog"
	"github.com/china-wanxiang-blockchain/nova-snowflake/snowflake"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type wxIdPlugin struct {
	idGenerator snowflake.Snowflake
	logger      nlog.Logger
}

// NewWxIdPlugin 创建插件实例
// 参数
//
//	logger - 日志
//	idGenerator - id生成
func NewWxIdPlugin(logger nlog.Logger, idGenerator snowflake.Snowflake) gorm.Plugin {
	return &wxIdPlugin{
		idGenerator: idGenerator,
		logger:      logger,
	}
}

func (*wxIdPlugin) Name() string {
	return "wx_id_plugin"
}

func (w *wxIdPlugin) Initialize(db *gorm.DB) error {
	if w.idGenerator == nil {
		w.idGenerator = snowflake.InitDefaultSnowflake(w.logger)
	}
	return db.Callback().Create().Before("gorm:create").Register("wx_before_create", w.setId)
}

func (w *wxIdPlugin) setId(db *gorm.DB) {
	idField := db.Statement.Schema.LookUpField("id")
	if idField == nil {
		return
	}
	idType := idField.Tag.Get("idType")
	if idType != "assign" {
		return
	}

	destValue := reflect.Indirect(reflect.ValueOf(db.Statement.Dest))
	//批量添加
	if destValue.Kind() == reflect.Slice || destValue.Kind() == reflect.Array {
		w.forBatch(db, idField)
		return
	}
	//单个添加
	w.forSingle(db, idField)
}

func (w *wxIdPlugin) forSingle(db *gorm.DB, idField *schema.Field) {
	switch t := db.Statement.Dest.(type) {
	case map[string]interface{}:
		if v, ok := t[idField.Name]; !ok || v == nil || v == "" {
			t[idField.Name] = w.idGenerator.NextId()
		}
	case *map[string]interface{}:
		t1 := *t
		if v, ok := t1[idField.Name]; !ok || v == nil || v == "" {
			t1[idField.Name] = w.idGenerator.NextId()
		}
	default:
		if _, isZero := idField.ValueOf(db.Statement.Context, db.Statement.ReflectValue); isZero {
			err := idField.Set(db.Statement.Context, db.Statement.ReflectValue, w.idGenerator.NextId())
			if err != nil {
				w.logger.WithContext(db.Statement.Context).WithError(err).Error("set id error")
			}
		}
	}
}

func (w *wxIdPlugin) forBatch(db *gorm.DB, idField *schema.Field) {
	length := db.Statement.ReflectValue.Len()

	for i := 0; i < length; i++ {
		el := db.Statement.ReflectValue.Index(i)
		if el.Kind() == reflect.Ptr {
			el = el.Elem()
		}
		w.forElemOfSlice(db, idField, el)
	}
}

func (w *wxIdPlugin) forElemOfSlice(db *gorm.DB, idField *schema.Field, el reflect.Value) {
	switch el.Kind() {
	case reflect.Map:
		el.SetMapIndex(reflect.ValueOf(idField.Name), reflect.ValueOf(w.idGenerator.NextId()))
	default:
		if _, isZero := idField.ValueOf(db.Statement.Context, el); isZero {
			err := idField.Set(db.Statement.Context, el, w.idGenerator.NextId())
			if err != nil {
				w.logger.WithContext(db.Statement.Context).WithError(err).Error("set id error")
			}
		}
	}
}
