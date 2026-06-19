package repository

import (
	"context"
	"errors"

	"check-go-env/models"
	"gorm.io/gorm"
)

var (
	ErrUserExists    = errors.New("user with this username already exists")
	ErrUserNotFound  = errors.New("user not found")
)

// userRepository UserRepository 接口实现
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建 UserRepository 实例
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create 创建新用户记录
// 如果用户名已存在，返回错误
func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	// 检查用户名是否已存在
	var existing models.User
	if err := r.db.WithContext(ctx).Where("username = ?", user.Username).First(&existing).Error; err == nil {
		return ErrUserExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// 创建记录
	return r.db.WithContext(ctx).Create(user).Error
}

// GetByID 根据 ID 查询用户
func (r *userRepository) GetByID(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetByUsername 根据用户名查询用户
// 用于登录验证
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Update 更新用户信息
func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	// 检查用户是否存在
	var existing models.User
	if err := r.db.WithContext(ctx).First(&existing, user.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	// 如果用户名被修改，检查新用户名是否已被使用
	if existing.Username != user.Username {
		var duplicate models.User
		if err := r.db.WithContext(ctx).Where("username = ? AND id != ?", user.Username, user.ID).First(&duplicate).Error; err == nil {
			return ErrUserExists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}

	// 更新用户信息
	updates := map[string]interface{}{
		"username":  user.Username,
		"password":  user.Password,
		"email":     user.Email,
		"role":      user.Role,
		"is_active": user.IsActive,
	}

	return r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", user.ID).
		Updates(updates).Error
}

// List 分页查询用户列表
// 返回用户列表和总记录数
func (r *userRepository) List(ctx context.Context, page, size int) ([]models.User, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.User{})

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 应用分页
	if page > 0 && size > 0 {
		offset := (page - 1) * size
		query = query.Offset(offset).Limit(size)
	}

	// 查询数据
	var users []models.User
	if err := query.Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
