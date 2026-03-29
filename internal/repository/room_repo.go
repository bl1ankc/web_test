package repository

import (
	"errors"

	"github.com/example/webapp/internal/models"
	"gorm.io/gorm"
)

type RoomRepository struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) FindByID(id uint) (*models.ChatRoom, error) {
	var room models.ChatRoom
	err := r.db.First(&room, id).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// FindOrCreateDirect returns existing DM room between two users or creates one.
func (r *RoomRepository) FindOrCreateDirect(a, b uint) (*models.ChatRoom, error) {
	if a == b {
		return nil, errors.New("invalid peer")
	}
	var room models.ChatRoom
	err := r.db.Model(&models.ChatRoom{}).
		Joins("JOIN room_members m1 ON m1.room_id = chat_rooms.id AND m1.user_id = ?", a).
		Joins("JOIN room_members m2 ON m2.room_id = chat_rooms.id AND m2.user_id = ?", b).
		Where("chat_rooms.type = ?", "direct").
		First(&room).Error
	if err == nil {
		return &room, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	room = models.ChatRoom{Type: "direct"}
	if err := r.db.Create(&room).Error; err != nil {
		return nil, err
	}
	if err := r.db.Create(&models.RoomMember{RoomID: room.ID, UserID: a}).Error; err != nil {
		return nil, err
	}
	if err := r.db.Create(&models.RoomMember{RoomID: room.ID, UserID: b}).Error; err != nil {
		return nil, err
	}
	return &room, nil
}

// CreateGroup creates a group room and members (includes creator).
func (r *RoomRepository) CreateGroup(name string, creatorID uint, memberIDs []uint) (*models.ChatRoom, error) {
	if name == "" {
		return nil, errors.New("empty name")
	}
	seen := map[uint]struct{}{creatorID: {}}
	var uniq []uint
	for _, id := range memberIDs {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	room := &models.ChatRoom{Type: "group", Name: name}
	if err := r.db.Create(room).Error; err != nil {
		return nil, err
	}
	all := append([]uint{creatorID}, uniq...)
	for _, uid := range all {
		if err := r.db.Create(&models.RoomMember{RoomID: room.ID, UserID: uid}).Error; err != nil {
			return nil, err
		}
	}
	return room, nil
}

func (r *RoomRepository) IsMember(roomID, userID uint) (bool, error) {
	var n int64
	err := r.db.Model(&models.RoomMember{}).Where("room_id = ? AND user_id = ?", roomID, userID).Count(&n).Error
	return n > 0, err
}

// ListForUser returns rooms the user belongs to, newest activity first.
func (r *RoomRepository) ListForUser(userID uint) ([]models.ChatRoom, error) {
	var rooms []models.ChatRoom
	err := r.db.Raw(`
		SELECT r.* FROM chat_rooms r
		INNER JOIN room_members m ON m.room_id = r.id AND m.user_id = ?
		ORDER BY r.updated_at DESC
	`, userID).Scan(&rooms).Error
	return rooms, err
}

func (r *RoomRepository) OtherMemberInDirect(roomID, selfID uint) (*models.User, error) {
	var u models.User
	err := r.db.Where(
		"id IN (SELECT user_id FROM room_members WHERE room_id = ? AND user_id != ?)",
		roomID, selfID,
	).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}
