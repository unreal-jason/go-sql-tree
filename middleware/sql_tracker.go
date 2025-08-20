package middleware

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"go-sql-tree/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SQLTracker SQL调用追踪器
type SQLTracker struct {
	traceEnabled bool
	currentDepth int
	parentStack  []string
}

// NewSQLTracker 创建新的SQL追踪器
func NewSQLTracker() *SQLTracker {
	return &SQLTracker{
		traceEnabled: true,
		currentDepth: 0,
		parentStack:  make([]string, 0),
	}
}

// 获取调用栈信息
func getCallStack() (serviceName, methodName string) {
	pc := make([]uintptr, 10)
	n := runtime.Callers(4, pc)
	frames := runtime.CallersFrames(pc[:n])
	
	for {
		frame, more := frames.Next()
		if !more {
			break
		}
		
		// 跳过runtime和gorm相关栈
		if strings.Contains(frame.Function, "runtime.") || 
		   strings.Contains(frame.Function, "gorm.io/") {
			continue
		}
		
		parts := strings.Split(frame.Function, ".")
		if len(parts) >= 2 {
			serviceName = parts[len(parts)-2]
			methodName = parts[len(parts)-1]
			break
		}
	}
	
	if serviceName == "" {
		serviceName = "unknown"
	}
	if methodName == "" {
		methodName = "unknown"
	}
	
	return
}

// 格式化SQL语句
func formatSQL(sql string) string {
	// 简单清理多余的空格和换行
	sql = strings.TrimSpace(sql)
	sql = strings.ReplaceAll(sql, "\n", " ")
	sql = strings.ReplaceAll(sql, "\t", " ")
	for strings.Contains(sql, "  ") {
		sql = strings.ReplaceAll(sql, "  ", " ")
	}
	return sql
}

// 获取参数字符串
func getParameters(db *gorm.DB) string {
	stmt := db.Statement
	if stmt == nil || stmt.Vars == nil {
		return ""
	}
	
	params := make([]string, len(stmt.Vars))
	for i, v := range stmt.Vars {
		params[i] = fmt.Sprintf("%v", v)
	}
	
	return strings.Join(params, ", ")
}

// QueryCallback 查询回调
func (st *SQLTracker) QueryCallback(db *gorm.DB) {
	if !st.traceEnabled {
		return
	}
	
	st.executeWithTracking(db, "SELECT")
}

// CreateCallback 创建回调
func (st *SQLTracker) CreateCallback(db *gorm.DB) {
	if !st.traceEnabled {
		return
	}
	
	st.executeWithTracking(db, "INSERT")
}

// UpdateCallback 更新回调
func (st *SQLTracker) UpdateCallback(db *gorm.DB) {
	if !st.traceEnabled {
		return
	}
	
	st.executeWithTracking(db, "UPDATE")
}

// DeleteCallback 删除回调
func (st *SQLTracker) DeleteCallback(db *gorm.DB) {
	if !st.traceEnabled {
		return
	}
	
	st.executeWithTracking(db, "DELETE")
}

// 执行SQL并记录追踪信息
func (st *SQLTracker) executeWithTracking(db *gorm.DB, sqlType string) {
	startTime := time.Now()
	nodeID := uuid.New().String()
	
	// 获取父节点ID
	var parentID *string
	if len(st.parentStack) > 0 {
		parentID = &st.parentStack[len(st.parentStack)-1]
	}
	
	// 压入当前节点ID
	st.parentStack = append(st.parentStack, nodeID)
	st.currentDepth++
	
	// 获取调用信息
	serviceName, methodName := getCallStack()
	
	// 获取SQL语句
	sql := ""
	if db.Statement != nil {
		sql = formatSQL(db.Statement.SQL.String())
	}
	
	// 获取参数
	parameters := getParameters(db)
	
	// 执行原始操作
	defer func() {
		endTime := time.Now()
		duration := endTime.Sub(startTime).Milliseconds()
		
		// 判断是否为慢查询（超过100ms）
		isSlow := duration > 100
		
		// 临时禁用追踪，避免递归
		st.DisableTrace()
		defer st.EnableTrace()
		
		// 保存SQL节点
		sqlNode := &models.SqlNode{
			NodeID:      nodeID,
			SQL:         sql,
			SQLType:     sqlType,
			ServiceName: serviceName,
			MethodName:  methodName,
			ThreadName:  "main",
			Depth:       st.currentDepth,
			ParentID:    parentID,
			StartTime:   startTime,
			EndTime:     endTime,
			Duration:    duration,
			Parameters:  parameters,
			IsSlow:      isSlow,
		}
		
		models.DB.Create(sqlNode)
		
		// 弹出当前节点ID
		if len(st.parentStack) > 0 {
			st.parentStack = st.parentStack[:len(st.parentStack)-1]
		}
		st.currentDepth--
	}()
}

// EnableTrace 启用追踪
func (st *SQLTracker) EnableTrace() {
	st.traceEnabled = true
}

// DisableTrace 禁用追踪
func (st *SQLTracker) DisableTrace() {
	st.traceEnabled = false
}

// Clear 清空追踪数据
func (st *SQLTracker) Clear() {
	models.DB.Where("1 = 1").Delete(&models.SqlNode{})
	st.parentStack = make([]string, 0)
	st.currentDepth = 0
}