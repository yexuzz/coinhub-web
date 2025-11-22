package test

import (
	"context"
	"database/sql"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yexuzz/coinhub-web/internal/model"
	"github.com/yexuzz/coinhub-web/internal/repository/dao"
	gormMysql "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"testing"
)

func Test_userDao_InsertUser(t *testing.T) {
	testCases := []struct {
		name string
		mock func(t *testing.T) *sql.DB
		ctx  context.Context
		user model.User

		wantID  int64
		wantErr error
	}{
		{
			name: "插入成功",
			mock: func(t *testing.T) *sql.DB {
				mockDB, mock, err := sqlmock.New()
				require.NoError(t, err)
				res := sqlmock.NewResult(3, 1)
				//这边预期的是正则表达式
				//这个写法的意思就是 只要是insert 到 user 的语句
				mock.ExpectExec("INSERT INTO `user` .*").WillReturnResult(res)
				return mockDB
			},
			ctx:  context.Background(),
			user: model.User{},

			wantID:  3,
			wantErr: nil,
		},
		{
			name: "手机号码冲突",
			mock: func(t *testing.T) *sql.DB {
				mockDB, mock, err := sqlmock.New()
				require.NoError(t, err)
				//这边预期的是正则表达式
				//这个写法的意思就是 只要是insert 到 user 的语句
				mock.ExpectExec("INSERT INTO `user` .*").WillReturnError(&mysql.MySQLError{
					Number: 1062,
				})
				return mockDB
			},
			ctx: context.Background(),
			user: model.User{
				Phone: sql.NullString{
					Valid:  true,
					String: "123",
				},
			},

			wantID:  0,
			wantErr: dao.ErrUserDuplicate,
		},
		{
			name: "数据库错误",
			mock: func(t *testing.T) *sql.DB {
				mockDB, mock, err := sqlmock.New()
				require.NoError(t, err)
				//这边预期的是正则表达式
				//这个写法的意思就是 只要是insert 到 user 的语句
				mock.ExpectExec("INSERT INTO `user` .*").WillReturnError(errors.New("db错误"))
				return mockDB
			},
			ctx: context.Background(),
			user: model.User{
				Phone: sql.NullString{
					Valid:  true,
					String: "123",
				},
			},

			wantID:  0,
			wantErr: errors.New("db错误"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := gorm.Open(gormMysql.New(gormMysql.Config{
				Conn: tc.mock(t),
				//Select Version
				SkipInitializeWithVersion: true,
			}), &gorm.Config{
				//mockDB 不需要ping
				DisableAutomaticPing:   true,
				SkipDefaultTransaction: true,
			})
			require.NoError(t, err)
			d := dao.NewUserDao(db)

			user, err := d.InsertUser(tc.ctx, tc.user)
			assert.Equal(t, tc.wantErr, err)
			assert.Equal(t, user.ID, tc.wantID)
		})
	}
}
