package post

import (
	"encoding/base64"
	"fmt"
	"os"
	"time"
)

var postList []*Post
var root, _ = os.Getwd()
var imgRoot = root + "\\web\\static\\img\\"

type Post struct {
	ID          int
	Title       string
	TextContent string
	ImgContent  string
	DatePost    time.Time

	TopicID int
	UserID  int
}

func NewPost(title string, textContent string, imgBase64 string, datePost time.Time, topicID int, userID int) *Post {
	var ID = len(postList)
	var newPost = &Post{ID: ID, Title: title, TextContent: textContent, ImgContent: imgSavePost(ID, imgBase64), DatePost: datePost, TopicID: topicID, UserID: userID}
	postList = append(postList, newPost)
	return newPost
}

func imgSavePost(postID int, imgData64 string) (imgPath string) {
	imgPath = ""
	if imgData64 != "" {
		imgPath = fmt.Sprintf("img_post%d.png", postID)
		imageData, err := base64.StdEncoding.DecodeString(imgData64)
		if err != nil {
			fmt.Println("Failed to decode image:", err)
			return "error-img.png"
		}
		err = os.WriteFile(imgRoot+imgPath, imageData, 0644)
		if err != nil {
			fmt.Println("Failed to save image:", err)
			return "error-img.png"
		}
	}
	return
}

func (post *Post) toFront() (output FrontPost) {
	output.ID = post.ID
	output.Title = post.Title
	output.TextContent = post.TextContent
	output.ImgContent = post.ImgContent
	output.Date = post.DatePost
	output.User = *getUserById(post.UserID)
	output.Comments = post.getComments()
	return
}

func (post *Post) getComments() (output []FrontCommentary) {
	for _, comment := range commentaryList {
		if comment.PostID == post.ID {
			output = append(output, comment.toFront())
		}
	}
	return
}

func getPostById(ID int) *Post {
	for _, post := range postList {
		if post.ID == ID {
			return post
		}
	}
	return nil
}

type FrontPost struct {
	ID          int
	Title       string
	TextContent string
	ImgContent  string
	Date        time.Time
	User        User
	Comments    []FrontCommentary
}
