package plugin

import (
	"context"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"gorm.io/gorm"
	"reflect"
)

type wxTimestampPlugin struct {
	logger logger.Logger
}

func NewTimestampPlugin(logger logger.Logger) gorm.Plugin {
	return &wxTimestampPlugin{
		logger: logger,
	}
}

func (*wxTimestampPlugin) Name() string {
	return "wx_timestamp_plugin"
}

func (w *wxTimestampPlugin) Initialize(db *gorm.DB) error {
	err := db.Callback().Create().Before("gorm:create").Register("wx_before_create_for_update_at", w.setUpdateAt)
	if err != nil {
		return err
	}
	return db.Callback().Update().Before("gorm:update").Register("wx_before_update", w.setUpdateAt)
}

func (w *wxTimestampPlugin) setUpdateAt(db *gorm.DB) {
	switch t := db.Statement.Dest.(type) {
	case map[string]interface{}:
		t["updated_at"] = gorm.Expr("unix_timestamp()")
	case *map[string]interface{}:
		var t1 = *t
		t1["updated_at"] = gorm.Expr("unix_timestamp()")
	default:
		if updatedAtField := db.Statement.Schema.LookUpField("updated_at"); updatedAtField != nil {
			// struct不生效，
			//重写字段的ValueOf实现值替换
			updatedAtField.ValueOf = func(ctx context.Context, value2 reflect.Value) (value interface{}, zero bool) {
				return gorm.Expr("unix_timestamp()"), false
			}
		}
	}
}
