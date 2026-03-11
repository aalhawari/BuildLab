package handlers

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"buildlab/internal/realtime"

	"github.com/gin-gonic/gin"
)

var allowedTypes = map[string]bool{
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".mp4":  true,
	".mov":  true,
	".txt":  true,
}

func ShowUpload(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		memberRole := "admin"
		if user.Role != "admin" {
			member, err := deps.DB.GetProjectMember(c.Request.Context(), projectID, user.ID)
			if err != nil {
				redirectWithError(c, "/projects/"+c.Param("id"), "You are not a project member.")
				return
			}
			memberRole = member.MemberRole
		}

		render(c, deps, "upload", gin.H{
			"Title":            "Upload Files",
			"ProjectID":        projectID,
			"CanManageProject": hasProjectPower(user.Role, memberRole),
			"Message":          c.Query("message"),
			"Error":            c.Query("error"),
		})
	}
}

func UploadFile(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		if _, err := deps.DB.GetProject(c.Request.Context(), projectID, user.ID, user.Role); err != nil {
			redirectWithError(c, "/dashboard", "Project not found.")
			return
		}

		_, header, err := c.Request.FormFile("file")
		if err != nil {
			redirectWithError(c, "/projects/"+c.Param("id")+"/upload", "Please choose a file.")
			return
		}

		if header.Size > deps.Config.MaxUploadSize {
			redirectWithError(c, "/projects/"+c.Param("id")+"/upload", "File exceeds the upload limit.")
			return
		}

		ext := strings.ToLower(filepath.Ext(header.Filename))
		if !allowedTypes[ext] {
			redirectWithError(c, "/projects/"+c.Param("id")+"/upload", "File type is not supported.")
			return
		}

		storedName := fmt.Sprintf("%d_%d%s", projectID, time.Now().UnixNano(), ext)
		targetPath := filepath.Join(deps.Config.UploadDir, storedName)

		if err := c.SaveUploadedFile(header, targetPath); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id")+"/upload", "Unable to save the file.")
			return
		}

		if err := deps.DB.CreateFile(c.Request.Context(), projectID, user.ID, header.Filename, storedName, ext, header.Size); err != nil {
			_ = os.Remove(targetPath)
			redirectWithError(c, "/projects/"+c.Param("id")+"/upload", "Unable to save file metadata.")
			return
		}

		_ = deps.DB.NotifyProjectMembers(c.Request.Context(), projectID, user.ID, "New file uploaded", header.Filename, "/projects/"+c.Param("id"))
		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "upload_file", "project", projectID, "Uploaded "+header.Filename)
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{Type: "activity", ProjectID: projectID, Author: user.Email, Body: "uploaded " + header.Filename, Timestamp: time.Now().Format(time.RFC3339)})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "File uploaded.")
	}
}

func DeleteFile(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		fileID, _ := strconv.ParseInt(c.Param("fileId"), 10, 64)
		fileRecord, err := deps.DB.GetFile(c.Request.Context(), fileID)
		if err != nil {
			redirectWithError(c, "/dashboard", "File not found.")
			return
		}

		memberRole := "admin"
		if user.Role != "admin" {
			member, err := deps.DB.GetProjectMember(c.Request.Context(), fileRecord.ProjectID, user.ID)
			if err != nil {
				redirectWithError(c, "/dashboard", "You are not allowed to delete this file.")
				return
			}
			memberRole = member.MemberRole
			if user.ID != fileRecord.UploaderID && !hasProjectPower(user.Role, memberRole) {
				redirectWithError(c, "/projects/"+strconv.FormatInt(fileRecord.ProjectID, 10), "Only the uploader, a manager, or the owner can delete this file.")
				return
			}
		}


		if err := deps.DB.DeleteFile(c.Request.Context(), fileID); err != nil {
			redirectWithError(c, "/projects/"+strconv.FormatInt(fileRecord.ProjectID, 10), "Unable to delete file.")
			return
		}

		_ = os.Remove(filepath.Join(deps.Config.UploadDir, fileRecord.StoredName))
		_ = deps.DB.NotifyProjectMembers(c.Request.Context(), fileRecord.ProjectID, user.ID, "File removed", fileRecord.FileName, "/projects/"+strconv.FormatInt(fileRecord.ProjectID, 10))
		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "delete_file", "project", fileRecord.ProjectID, "Deleted "+fileRecord.FileName)
		deps.RealtimeHub.Broadcast(fileRecord.ProjectID, realtime.Message{Type: "activity", ProjectID: fileRecord.ProjectID, Author: user.Email, Body: "deleted " + fileRecord.FileName, Timestamp: time.Now().Format(time.RFC3339)})
		redirectWithMessage(c, "/projects/"+strconv.FormatInt(fileRecord.ProjectID, 10), "File deleted.")
	}
}
