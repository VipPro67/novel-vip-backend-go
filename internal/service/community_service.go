package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vippro67/novel-vip-backend-go/internal/dto"
	"github.com/vippro67/novel-vip-backend-go/internal/model"
	"github.com/vippro67/novel-vip-backend-go/internal/repository"
	resp "github.com/vippro67/novel-vip-backend-go/pkg/response"
)

type GroupService struct {
	groupRepo  *repository.GroupRepository
	memberRepo *repository.GroupMemberRepository
	userRepo   *repository.UserRepository
}

func NewGroupService(groupRepo *repository.GroupRepository, memberRepo *repository.GroupMemberRepository, userRepo *repository.UserRepository) *GroupService {
	return &GroupService{groupRepo: groupRepo, memberRepo: memberRepo, userRepo: userRepo}
}

func mapGroup(item *model.Group) dto.GroupDTO {
	out := dto.GroupDTO{
		ID:          item.ID,
		IsActive:    item.IsActive,
		IsDeleted:   item.IsDeleted,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
		Name:        item.Name,
		Description: item.Description,
	}
	if item.CreatedBy != nil {
		out.CreatedBy = *item.CreatedBy
	}
	if item.UpdatedBy != nil {
		out.UpdatedBy = *item.UpdatedBy
	}
	return out
}

func mapGroupMember(item *model.GroupMember) dto.GroupMemberDTO {
	name := item.DisplayName
	if name == "" && item.User != nil {
		name = item.User.FullName
	}
	return dto.GroupMemberDTO{
		ID:          item.ID,
		UserID:      item.UserID,
		GroupID:     item.GroupID,
		IsAdmin:     item.IsAdmin,
		DisplayName: name,
		JoinedAt:    item.CreatedAt.Format(timeLayout),
	}
}

const timeLayout = time.RFC3339

func (s *GroupService) GetAll(page, size int, orderBy, dir string) ([]dto.GroupDTO, error) {
	items, _, err := s.groupRepo.FindAll(page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.GroupDTO, 0, len(items))
	for i := range items {
		out = append(out, mapGroup(&items[i]))
	}
	return out, nil
}

func (s *GroupService) GetMyGroups(userID uuid.UUID, page, size int, orderBy, dir string) (*resp.PageResponse[dto.GroupDTO], error) {
	items, total, err := s.memberRepo.FindGroupsByUser(userID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.GroupDTO, 0, len(items))
	for i := range items {
		out = append(out, mapGroup(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *GroupService) GetByID(id uuid.UUID) (*dto.GroupDTO, error) {
	item, err := s.groupRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	out := mapGroup(item)
	return &out, nil
}

func (s *GroupService) Create(userID uuid.UUID, req dto.CreateGroupDTO) (*dto.GroupDTO, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	group := &model.Group{Name: req.Name, Description: req.Description}
	if err := s.groupRepo.Save(group); err != nil {
		return nil, err
	}
	member := &model.GroupMember{
		UserID:      userID,
		User:        user,
		GroupID:     group.ID,
		Group:       group,
		IsAdmin:     true,
		DisplayName: user.FullName,
	}
	if err := s.memberRepo.Save(member); err != nil {
		return nil, err
	}
	out := mapGroup(group)
	return &out, nil
}

func (s *GroupService) Update(currentUserID, id uuid.UUID, req dto.UpdateGroupDTO) (*dto.GroupDTO, error) {
	member, err := s.memberRepo.FindByUserAndGroup(currentUserID, id)
	if err != nil {
		return nil, err
	}
	if member == nil || !member.IsAdmin {
		return nil, errors.New("you are not authorized to update this group")
	}
	group, err := s.groupRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	group.Name = req.Name
	group.Description = req.Description
	if err := s.groupRepo.Save(group); err != nil {
		return nil, err
	}
	out := mapGroup(group)
	return &out, nil
}

func (s *GroupService) Delete(currentUserID, id uuid.UUID) error {
	member, err := s.memberRepo.FindByUserAndGroup(currentUserID, id)
	if err != nil {
		return err
	}
	if member == nil || !member.IsAdmin {
		return errors.New("you are not authorized to delete this group")
	}
	group, err := s.groupRepo.FindByID(id)
	if err != nil {
		return err
	}
	return s.groupRepo.Delete(group)
}

func (s *GroupService) GetMembers(groupID uuid.UUID, page, size int, orderBy, dir string) (*resp.PageResponse[dto.GroupMemberDTO], error) {
	items, total, err := s.memberRepo.FindByGroup(groupID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.GroupMemberDTO, 0, len(items))
	for i := range items {
		out = append(out, mapGroupMember(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *GroupService) AddMember(currentUserID, groupID uuid.UUID, req dto.GroupMemberDTO) (*dto.GroupMemberDTO, error) {
	adminMembership, err := s.memberRepo.FindByUserAndGroup(currentUserID, groupID)
	if err != nil {
		return nil, err
	}
	if adminMembership == nil || !adminMembership.IsAdmin {
		return nil, errors.New("you are not authorized to add members to this group")
	}
	existing, err := s.memberRepo.FindByUserAndGroup(req.UserID, groupID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("user is already a member of the group")
	}
	user, err := s.userRepo.FindByID(req.UserID)
	if err != nil {
		return nil, err
	}
	member := &model.GroupMember{
		UserID:      req.UserID,
		User:        user,
		GroupID:     groupID,
		IsAdmin:     req.IsAdmin,
		DisplayName: req.DisplayName,
	}
	if member.DisplayName == "" {
		member.DisplayName = user.FullName
	}
	if err := s.memberRepo.Save(member); err != nil {
		return nil, err
	}
	out := mapGroupMember(member)
	return &out, nil
}

func (s *GroupService) RemoveMember(currentUserID, groupID, memberUserID uuid.UUID) error {
	adminMembership, err := s.memberRepo.FindByUserAndGroup(currentUserID, groupID)
	if err != nil {
		return err
	}
	if adminMembership == nil || !adminMembership.IsAdmin {
		return errors.New("you are not authorized to remove members from this group")
	}
	member, err := s.memberRepo.FindByUserAndGroup(memberUserID, groupID)
	if err != nil {
		return err
	}
	if member == nil {
		return errors.New("user is not a member of the group")
	}
	return s.memberRepo.Delete(member)
}

func (s *GroupService) Leave(currentUserID, groupID uuid.UUID) error {
	member, err := s.memberRepo.FindByUserAndGroup(currentUserID, groupID)
	if err != nil {
		return err
	}
	if member == nil {
		return errors.New("you are not a member of this group")
	}
	return s.memberRepo.Delete(member)
}

type MessageService struct {
	repo       *repository.MessageRepository
	memberRepo *repository.GroupMemberRepository
	userRepo   *repository.UserRepository
	groupRepo  *repository.GroupRepository
}

func NewMessageService(repo *repository.MessageRepository, memberRepo *repository.GroupMemberRepository, userRepo *repository.UserRepository, groupRepo *repository.GroupRepository) *MessageService {
	return &MessageService{repo: repo, memberRepo: memberRepo, userRepo: userRepo, groupRepo: groupRepo}
}

func mapMessage(item *model.Message) dto.MessageDTO {
	out := dto.MessageDTO{
		ID:        item.ID,
		IsActive:  item.IsActive,
		IsDeleted: item.IsDeleted,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
		Content:   item.Content,
		IsRead:    item.IsRead,
	}
	if item.CreatedBy != nil {
		out.CreatedBy = *item.CreatedBy
	}
	if item.UpdatedBy != nil {
		out.UpdatedBy = *item.UpdatedBy
	}
	if item.Sender != nil {
		out.Sender = mapUserSummary(item.Sender)
	}
	if item.Receiver != nil {
		out.Receiver = mapUserSummary(item.Receiver)
	}
	if item.Group != nil {
		group := mapGroup(item.Group)
		out.Group = &group
	}
	return out
}

func (s *MessageService) GetAll(page, size int, orderBy, dir string) (*resp.PageResponse[dto.MessageDTO], error) {
	items, total, err := s.repo.FindAll(page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.MessageDTO, 0, len(items))
	for i := range items {
		out = append(out, mapMessage(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *MessageService) Search(currentUserID uuid.UUID, content string) ([]dto.MessageDTO, error) {
	items, err := s.repo.Search(content, currentUserID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.MessageDTO, 0, len(items))
	for i := range items {
		out = append(out, mapMessage(&items[i]))
	}
	return out, nil
}

func (s *MessageService) GetMyConversations(currentUserID uuid.UUID) ([]dto.MessageDTO, error) {
	items, err := s.repo.FindByUser(currentUserID)
	if err != nil {
		return nil, err
	}
	latestByKey := make(map[string]model.Message)
	for i := range items {
		item := items[i]
		key := conversationKey(currentUserID, &item)
		if key == "" {
			continue
		}
		existing, ok := latestByKey[key]
		if !ok || item.CreatedAt.After(existing.CreatedAt) {
			latestByKey[key] = item
		}
	}
	out := make([]dto.MessageDTO, 0, len(latestByKey))
	for _, item := range latestByKey {
		msg := mapMessage(&item)
		out = append(out, msg)
	}
	return out, nil
}

func conversationKey(currentUserID uuid.UUID, item *model.Message) string {
	if item.GroupID != nil {
		return "group:" + item.GroupID.String()
	}
	if item.SenderID == currentUserID && item.ReceiverID != nil {
		return "dm:" + item.ReceiverID.String()
	}
	if item.ReceiverID != nil {
		return "dm:" + item.SenderID.String()
	}
	return ""
}

func (s *MessageService) GetByReceiverOrGroup(currentUserID, id uuid.UUID, page, size int, orderBy, dir string) (*resp.PageResponse[dto.MessageDTO], error) {
	items, total, err := s.repo.FindConversation(id, currentUserID, page*size, size, orderBy, dir)
	if err != nil {
		return nil, err
	}
	out := make([]dto.MessageDTO, 0, len(items))
	for i := range items {
		out = append(out, mapMessage(&items[i]))
	}
	return toPage(out, total, page, size), nil
}

func (s *MessageService) Create(currentUserID uuid.UUID, req dto.CreateMessageDTO) (*dto.MessageDTO, error) {
	if req.GroupID == nil && req.ReceiverID == nil {
		return nil, errors.New("either groupId or receiverId must be provided")
	}
	sender, err := s.userRepo.FindByID(currentUserID)
	if err != nil {
		return nil, err
	}
	item := &model.Message{
		SenderID: currentUserID,
		Sender:   sender,
		Content:  req.Content,
		IsRead:   false,
	}
	if req.GroupID != nil {
		member, err := s.memberRepo.FindByUserAndGroup(currentUserID, *req.GroupID)
		if err != nil {
			return nil, err
		}
		if member == nil {
			return nil, errors.New("you are not a member of this group")
		}
		group, err := s.groupRepo.FindByID(*req.GroupID)
		if err != nil {
			return nil, err
		}
		item.GroupID = req.GroupID
		item.Group = group
	} else if req.ReceiverID != nil {
		receiver, err := s.userRepo.FindByID(*req.ReceiverID)
		if err != nil {
			return nil, err
		}
		item.ReceiverID = req.ReceiverID
		item.Receiver = receiver
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	item, _ = s.repo.FindByID(item.ID)
	out := mapMessage(item)
	return &out, nil
}

func (s *MessageService) Update(currentUserID, id uuid.UUID, req dto.MessageDTO) (*dto.MessageDTO, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if item.SenderID != currentUserID {
		return nil, errors.New("not authorized to update this message")
	}
	item.Content = strings.TrimSpace(req.Content)
	if req.IsRead {
		item.IsRead = true
	}
	if err := s.repo.Save(item); err != nil {
		return nil, err
	}
	item, _ = s.repo.FindByID(item.ID)
	out := mapMessage(item)
	return &out, nil
}

func (s *MessageService) Delete(currentUserID, id uuid.UUID) error {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if item.SenderID != currentUserID {
		return fmt.Errorf("not authorized to delete this message")
	}
	return s.repo.Delete(item)
}
