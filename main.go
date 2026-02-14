package main

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// ConnectDatabase inicializa SQLite y crea las tablas
func ConnectDatabase() {
	database, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("¡Fallo al conectar a la base de datos!")
	}

	database.AutoMigrate(&Todo{})
	DB = database
}

func main() {
	r := gin.Default()

	// 1. Configuración de CORS (Permite que el navegador haga peticiones sin bloqueos)
	r.Use(cors.Default())

	// 2. Conexión a la base de datos
	ConnectDatabase()

	// 3. Servir archivos estáticos del Frontend
	r.Static("/web", "./static")

	// Redirección automática de la raíz al frontend
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/web/index.html")
	})

	// --- RUTAS DE LA API (ENDPOINT) ---

	// Listar tareas
	r.GET("/todos", func(c *gin.Context) {
		var todos []Todo
		DB.Find(&todos)
		c.JSON(http.StatusOK, gin.H{"data": todos})
	})

	// Crear tarea
	r.POST("/todos", func(c *gin.Context) {
		var input Todo
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
			return
		}
		DB.Create(&input)
		c.JSON(http.StatusCreated, gin.H{"data": input})
	})

	// Actualizar tarea
	r.PUT("/todos/:id", func(c *gin.Context) {
		var todo Todo
		id := c.Param("id")

		if err := DB.First(&todo, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Tarea no encontrada"})
			return
		}

		var input Todo
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
			return
		}

		DB.Model(&todo).Updates(input)
		c.JSON(http.StatusOK, gin.H{"data": todo})
	})

	// Borrar tarea
	r.DELETE("/todos/:id", func(c *gin.Context) {
		var todo Todo
		id := c.Param("id")

		if err := DB.First(&todo, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Tarea no encontrada"})
			return
		}

		DB.Delete(&todo)
		c.JSON(http.StatusOK, gin.H{"data": "Tarea eliminada correctamente"})
	})

	// 4. Iniciar el servidor
	r.Run(":8080")
}
