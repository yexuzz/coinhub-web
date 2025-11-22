package integration

import (
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/yexuzz/coinhub-web/internal/dto/input"
	"github.com/yexuzz/coinhub-web/internal/errs"
	jwt2 "github.com/yexuzz/coinhub-web/internal/handler/jwt"

	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/ioc"
	"github.com/yexuzz/coinhub-web/pkg/ginx"
	"github.com/yexuzz/ekit/net/httpx/httptestx"
	"gorm.io/gorm"
	"net/http"
	"testing"
)

// 测试套件
type PostTestSuite struct {
	suite.Suite
	server *gin.Engine
	db     *gorm.DB
}

func (s *PostTestSuite) TestEditPost() {
	testCases := []struct {
		name   string
		req    input.EditPostReq
		before func(t *testing.T)
		after  func(t *testing.T)

		wantCode int
		wantRes  ginx.Result
	}{
		{
			name: "新建帖子成功",
			before: func(t *testing.T) {

			},
			after: func(t *testing.T) {
				var post model.Post
				err := s.db.Where("id = ?", 1).First(&post).Error
				assert.NoError(t, err)
				assert.True(t, post.CreateTime > 0)
				assert.True(t, post.UpdateTime > 0)
				post.CreateTime = 0
				post.UpdateTime = 0
				assert.Equal(t, model.Post{
					ID:      1,
					Title:   "标题",
					Content: "内容",
					Type:    1,

					Status:   "",
					AuthorID: "393619cc-9a0e-42f1-86d2-d2b5971e83a0",
				}, post)
			},
			req: input.EditPostReq{
				Post: input.Post{
					Title:   "标题",
					Content: "内容",
				},
			},
			wantCode: http.StatusOK,
			wantRes:  errs.SuccessResult,
		},
		{
			name: "修改已有帖子",
			before: func(t *testing.T) {
				//提前准备数据
				err := s.db.Create(&model.Post{
					ID:         2,
					Title:      "标题2",
					Content:    "内容2",
					AuthorID:   "393619cc-9a0e-42f1-86d2-d2b5971e83a0",
					CreateTime: 222,
					UpdateTime: 222,
				}).Error
				assert.NoError(t, err)
			},
			after: func(t *testing.T) {
				var post model.Post
				err := s.db.Where("id = ?", 2).First(&post).Error
				assert.NoError(t, err)
				assert.True(t, post.UpdateTime > 0)
				post.UpdateTime = 0
				assert.Equal(t, model.Post{
					ID:      2,
					Title:   "新标题",
					Content: "新内容",
					Type:    1,

					Status:     "",
					AuthorID:   "393619cc-9a0e-42f1-86d2-d2b5971e83a0",
					CreateTime: 222,
				}, post)
			},
			req: input.EditPostReq{
				Post: input.Post{
					ID:      2,
					Title:   "新标题",
					Content: "新内容",
				},
			},
			wantCode: http.StatusOK,
			wantRes:  errs.SuccessResult,
		},
	}

	for _, tc := range testCases {
		s.T().Run(tc.name, func(t *testing.T) {
			tc.before(t)
			reqBody, err := json.Marshal(tc.req)
			assert.NoError(t, err)
			req, err := http.NewRequest(http.MethodPost, "/post/edit", bytes.NewBuffer(reqBody))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "zhuguangfeng")

			recorder := httptestx.NewJSONResponseRecorder[ginx.Result]()

			//这是http请求进去gin的框架入口

			s.server.ServeHTTP(recorder, req)
			assert.Equal(t, tc.wantCode, recorder.Code)
			resp, err := recorder.Scan()
			require.NoError(t, err)
			assert.Equal(t, tc.wantRes, resp)
			tc.after(t)
		})
	}
}

// 在所有测试执行之前，初始化一些东西
func (s *PostTestSuite) SetupSuite() {
	//s.server = startup.Init().WebServer
	s.db = ioc.InitDB(nil)

	s.server = gin.Default()
	s.server.Use(func(ctx *gin.Context) {
		ctx.Set("user", jwt2.UserClaims{
			UserID: "393619cc-9a0e-42f1-86d2-d2b5971e83a0",
		})
	})
	//postHdl := startup.InitPostWebHandler()
	//postHdl.RegisterRoutes(s.server)
}

func (s *PostTestSuite) TearDownTest() {
	//清空所有数据 并且自增主键恢复到1
	s.db.Exec("TRUNCATE TABLE post")
}

func TestPost(t *testing.T) {
	suite.Run(t, &PostTestSuite{})
}
