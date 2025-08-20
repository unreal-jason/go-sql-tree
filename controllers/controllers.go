package controllers

import (
	"go-sql-tree/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Index 首页
func Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "SQL调用树可视化",
	})
}

// GetSQLTree 获取SQL调用树数据
func GetSQLTree(c *gin.Context) {
	var sqlNodes []models.SqlNode
	
	// 获取所有SQL节点
	if err := models.DB.Order("created_at asc").Find(&sqlNodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取数据失败",
		})
		return
	}
	
	// 构建树形结构
	rootNodes := buildTree(sqlNodes)
	
	c.JSON(http.StatusOK, gin.H{
		"data": rootNodes,
		"total": len(sqlNodes),
	})
}

// SQLTreeNode 树节点结构
type SQLTreeNode struct {
	models.SqlNode
	Children []SQLTreeNode `json:"children"`
}

// buildTree 构建树形结构
func buildTree(nodes []models.SqlNode) []SQLTreeNode {
	nodeMap := make(map[string]*SQLTreeNode)
	var rootNodes []SQLTreeNode
	
	// 初始化所有节点
	for i := range nodes {
		node := SQLTreeNode{
			SqlNode:  nodes[i],
			Children: make([]SQLTreeNode, 0),
		}
		nodeMap[nodes[i].NodeID] = &node
	}
	
	// 构建父子关系
	for i := range nodes {
		node := nodeMap[nodes[i].NodeID]
		if nodes[i].ParentID == nil {
			// 根节点
			rootNodes = append(rootNodes, *node)
		} else {
			// 子节点
			if parent, exists := nodeMap[*nodes[i].ParentID]; exists {
				parent.Children = append(parent.Children, *node)
			}
		}
	}
	
	return rootNodes
}

// RunDemo 运行演示
func RunDemo(c *gin.Context) {
	// 清空旧数据
	models.DB.Where("1 = 1").Delete(&models.SqlNode{})
	
	// 简化演示：只创建少量数据
	user := models.User{
		Name:  "测试用户",
		Email: "test@example.com",
	}
	models.DB.Create(&user)
	
	// 简单查询
	var users []models.User
	models.DB.Find(&users)
	
	c.JSON(http.StatusOK, gin.H{
		"message": "演示数据已生成",
		"users_count": len(users),
	})
}

// ClearSQLNodes 清空SQL节点数据
func ClearSQLNodes(c *gin.Context) {
	if err := models.DB.Where("1 = 1").Delete(&models.SqlNode{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "清空数据失败",
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "数据已清空",
	})
}

// createDemoData 创建演示数据
func createDemoData() {
	// 创建用户
	user := models.User{
		Name:  "张三",
		Email: "zhangsan@example.com",
	}
	models.DB.Create(&user)
	
	// 创建订单
	orders := []models.Order{
		{
			UserID:      user.ID,
			OrderNumber: "ORD001",
			Amount:      99.99,
			Status:      "completed",
		},
		{
			UserID:      user.ID,
			OrderNumber: "ORD002",
			Amount:      149.99,
			Status:      "pending",
		},
	}
	models.DB.Create(&orders)
	
	// 创建更多用户
	users := []models.User{
		{Name: "李四", Email: "lisi@example.com"},
		{Name: "王五", Email: "wangwu@example.com"},
	}
	models.DB.Create(&users)
}

// getUserWithOrders 获取用户及其订单
func getUserWithOrders(userID uint) {
	var user models.User
	models.DB.Preload("Orders").First(&user, userID)
}

// getAllUsers 获取所有用户
func getAllUsers() {
	var users []models.User
	models.DB.Find(&users)
}

// createNewUser 创建新用户
func createNewUser() {
	user := models.User{
		Name:  "赵六",
		Email: "zhaoliu@example.com",
	}
	models.DB.Create(&user)
	
	// 创建订单
	order := models.Order{
		UserID:      user.ID,
		OrderNumber: "ORD003",
		Amount:      79.99,
		Status:      "new",
	}
	models.DB.Create(&order)
	
	// 更新订单状态
	models.DB.Model(&order).Update("status", "processing")
	
	// 删除测试数据
	models.DB.Delete(&order)
}