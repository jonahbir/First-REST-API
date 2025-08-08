package main

import(
	"net/http"
	
	"github.com/gin-gonic/gin"

)

// the struct we will  be using
type album struct{
	Id string `json:"id"`
	Title string `json:"title"`
	Artist string `json:"artist"`
	Price float64 `json:"price"`

}

// initalizing the album
var albums=[]album{{Id:"01",Title:"Olmaa Baay'ee",Artist: "Megersa",Price: 168},
{Id:"02",Title:"ni darbe",Artist: "Bacha",Price: 150},
{Id:"03",Title:"maal jaalalli",Artist: "Meheret",Price: 200}}

// the first page going to be displayed
func welcome_page(c *gin.Context){
	c.String(http.StatusOK, "welcome to the album! pls visit /Albums to get list")
}

// handler that handles the call for albums
func album_func(c *gin.Context){
	   c.IndentedJSON(http.StatusOK, albums)

}

// handler that adds new song to album

func add_album(c *gin.Context){
	var newAlbum album
	
	if err:=c.BindJSON(&newAlbum); err!=nil{
		return
	}

	albums= append(albums, newAlbum)

	c.IndentedJSON(http.StatusCreated,newAlbum)
}


func get_album_by_id(c * gin.Context){
// asign the param to id
id:=c.Param("id")

for _,a := range albums {
	if a.Id==id{
		c.IndentedJSON(http.StatusOK,a)
		return
	}
}
c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Album not found"} )
}






func main(){
	//add router
	router:=gin.Default()

// locate the handlers with ur router
	router.GET("/Albums",album_func)

	router.GET("/", welcome_page)

	router.POST("/Albums",add_album)

	router.GET("/Albums/:id",get_album_by_id)

	//start the server
	
	router.Run("localhost:8080")
}