// Code generated from meta collections. DO NOT EDIT.
package dsmodels

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/OpenSlides/openslides-go/datastore/dsfetch"
	"github.com/OpenSlides/openslides-go/datastore/dstypes"
	"github.com/shopspring/decimal"
)

// ActionWorker has all fields from action_worker.
type ActionWorker struct {
	Created   int
	ID        int
	Name      string
	Result    json.RawMessage
	State     dstypes.ActionWorker_State
	Timestamp int
	UserID    int
}

type actionWorkerBuilder struct {
	builder[actionWorkerBuilder, *actionWorkerBuilder, ActionWorker, *ActionWorker]
}

func (b *actionWorkerBuilder) lazy(ds *Fetch, idI any) *ActionWorker {
	id := idI.(int)
	c := ActionWorker{}
	ds.ActionWorker_Created(id).Lazy(&c.Created)
	ds.ActionWorker_ID(id).Lazy(&c.ID)
	ds.ActionWorker_Name(id).Lazy(&c.Name)
	ds.ActionWorker_Result(id).Lazy(&c.Result)
	ds.ActionWorker_State(id).Lazy(&c.State)
	ds.ActionWorker_Timestamp(id).Lazy(&c.Timestamp)
	ds.ActionWorker_UserID(id).Lazy(&c.UserID)
	return &c
}

func (b *actionWorkerBuilder) Preload(rel builderWrapperI) *actionWorkerBuilder {
	b.builder.Preload(rel)
	return b
}

func (r *Fetch) ActionWorker(ids ...int) *actionWorkerBuilder {
	return &actionWorkerBuilder{
		builder: builder[actionWorkerBuilder, *actionWorkerBuilder, ActionWorker, *ActionWorker]{
			ids:   ids,
			fetch: r,
			conv:  func(p *ActionWorker) ActionWorker { return *p },
		},
	}
}

// AgendaItem has all fields from agenda_item.
type AgendaItem struct {
	ChildIDs        []int
	Closed          bool
	Comment         string
	ContentObjectID string
	Duration        int
	ID              int
	IsHidden        bool
	IsInternal      bool
	ItemNumber      string
	Level           int
	MeetingID       int
	ParentID        dsfetch.Maybe[int]
	ProjectionIDs   []int
	TagIDs          []int
	Type            dstypes.AgendaItem_Type
	Weight          int
	ChildList       []AgendaItem
	ContentObject   AgendaItemContentObjectUnion
	Meeting         *Meeting
	Parent          *dsfetch.Maybe[AgendaItem]
	ProjectionList  []Projection
	TagList         []Tag
}

type agendaItemBuilder struct {
	builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]
}

func (b *agendaItemBuilder) lazy(ds *Fetch, idI any) *AgendaItem {
	id := idI.(int)
	c := AgendaItem{}
	ds.AgendaItem_ChildIDs(id).Lazy(&c.ChildIDs)
	ds.AgendaItem_Closed(id).Lazy(&c.Closed)
	ds.AgendaItem_Comment(id).Lazy(&c.Comment)
	ds.AgendaItem_ContentObjectID(id).Lazy(&c.ContentObjectID)
	ds.AgendaItem_Duration(id).Lazy(&c.Duration)
	ds.AgendaItem_ID(id).Lazy(&c.ID)
	ds.AgendaItem_IsHidden(id).Lazy(&c.IsHidden)
	ds.AgendaItem_IsInternal(id).Lazy(&c.IsInternal)
	ds.AgendaItem_ItemNumber(id).Lazy(&c.ItemNumber)
	ds.AgendaItem_Level(id).Lazy(&c.Level)
	ds.AgendaItem_MeetingID(id).Lazy(&c.MeetingID)
	ds.AgendaItem_ParentID(id).Lazy(&c.ParentID)
	ds.AgendaItem_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.AgendaItem_TagIDs(id).Lazy(&c.TagIDs)
	ds.AgendaItem_Type(id).Lazy(&c.Type)
	ds.AgendaItem_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *agendaItemBuilder) Preload(rel builderWrapperI) *agendaItemBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *agendaItemBuilder) ChildList() *agendaItemBuilder {
	return &agendaItemBuilder{
		builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChildIDs",
			relField: "ChildList",
			many:     true,
			conv:     func(p *AgendaItem) AgendaItem { return *p },
		},
	}
}

func (b *agendaItemBuilder) ContentObject() *agendaItemContentObjectUnionBuilder {
	return &agendaItemContentObjectUnionBuilder{
		builder: builder[agendaItemContentObjectUnionBuilder, *agendaItemContentObjectUnionBuilder, AgendaItemContentObjectUnion, AgendaItemContentObjectUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ContentObjectID",
			relField: "ContentObject",
			conv:     func(u AgendaItemContentObjectUnion) AgendaItemContentObjectUnion { return u },
		},
	}
}

type AgendaItemContentObjectUnion interface {
	isAgendaItemContentObjectUnion()
}

func (*Motion) isAgendaItemContentObjectUnion()      {}
func (*MotionBlock) isAgendaItemContentObjectUnion() {}
func (*Assignment) isAgendaItemContentObjectUnion()  {}
func (*Topic) isAgendaItemContentObjectUnion()       {}

type agendaItemContentObjectUnionBuilder struct {
	builder[agendaItemContentObjectUnionBuilder, *agendaItemContentObjectUnionBuilder, AgendaItemContentObjectUnion, AgendaItemContentObjectUnion]
}

func (b *agendaItemContentObjectUnionBuilder) lazy(ds *Fetch, id any) AgendaItemContentObjectUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "motion":
		builder := &motionBuilder{
			builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
				fetch: ds,
				conv:  func(p *Motion) Motion { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "motion_block":
		builder := &motionBlockBuilder{
			builder: builder[motionBlockBuilder, *motionBlockBuilder, MotionBlock, *MotionBlock]{
				fetch: ds,
				conv:  func(p *MotionBlock) MotionBlock { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "assignment":
		builder := &assignmentBuilder{
			builder: builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]{
				fetch: ds,
				conv:  func(p *Assignment) Assignment { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "topic":
		builder := &topicBuilder{
			builder: builder[topicBuilder, *topicBuilder, Topic, *Topic]{
				fetch: ds,
				conv:  func(p *Topic) Topic { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *agendaItemContentObjectUnionBuilder) Preload(rel builderWrapperI) *agendaItemContentObjectUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *agendaItemBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *agendaItemBuilder) Parent() *agendaItemBuilder {
	return &agendaItemBuilder{
		builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ParentID",
			relField: "Parent",
			conv:     func(p *AgendaItem) AgendaItem { return *p },
		},
	}
}

func (b *agendaItemBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *agendaItemBuilder) TagList() *tagBuilder {
	return &tagBuilder{
		builder: builder[tagBuilder, *tagBuilder, Tag, *Tag]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "TagIDs",
			relField: "TagList",
			many:     true,
			conv:     func(p *Tag) Tag { return *p },
		},
	}
}

func (r *Fetch) AgendaItem(ids ...int) *agendaItemBuilder {
	return &agendaItemBuilder{
		builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
			ids:   ids,
			fetch: r,
			conv:  func(p *AgendaItem) AgendaItem { return *p },
		},
	}
}

// Assignment has all fields from assignment.
type Assignment struct {
	AgendaItemID                   dsfetch.Maybe[int]
	AttachmentMeetingMediafileIDs  []int
	CandidateIDs                   []int
	DefaultPollDescription         string
	Description                    string
	HistoryEntryIDs                []int
	ID                             int
	ListOfSpeakersID               int
	MeetingID                      int
	NumberPollCandidates           bool
	OpenPosts                      int
	Phase                          dstypes.Assignment_Phase
	PollIDs                        []int
	ProjectionIDs                  []int
	SequentialNumber               int
	TagIDs                         []int
	Title                          string
	AgendaItem                     *dsfetch.Maybe[AgendaItem]
	AttachmentMeetingMediafileList []MeetingMediafile
	CandidateList                  []AssignmentCandidate
	HistoryEntryList               []HistoryEntry
	ListOfSpeakers                 *ListOfSpeakers
	Meeting                        *Meeting
	PollList                       []Poll
	ProjectionList                 []Projection
	TagList                        []Tag
}

type assignmentBuilder struct {
	builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]
}

func (b *assignmentBuilder) lazy(ds *Fetch, idI any) *Assignment {
	id := idI.(int)
	c := Assignment{}
	ds.Assignment_AgendaItemID(id).Lazy(&c.AgendaItemID)
	ds.Assignment_AttachmentMeetingMediafileIDs(id).Lazy(&c.AttachmentMeetingMediafileIDs)
	ds.Assignment_CandidateIDs(id).Lazy(&c.CandidateIDs)
	ds.Assignment_DefaultPollDescription(id).Lazy(&c.DefaultPollDescription)
	ds.Assignment_Description(id).Lazy(&c.Description)
	ds.Assignment_HistoryEntryIDs(id).Lazy(&c.HistoryEntryIDs)
	ds.Assignment_ID(id).Lazy(&c.ID)
	ds.Assignment_ListOfSpeakersID(id).Lazy(&c.ListOfSpeakersID)
	ds.Assignment_MeetingID(id).Lazy(&c.MeetingID)
	ds.Assignment_NumberPollCandidates(id).Lazy(&c.NumberPollCandidates)
	ds.Assignment_OpenPosts(id).Lazy(&c.OpenPosts)
	ds.Assignment_Phase(id).Lazy(&c.Phase)
	ds.Assignment_PollIDs(id).Lazy(&c.PollIDs)
	ds.Assignment_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.Assignment_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.Assignment_TagIDs(id).Lazy(&c.TagIDs)
	ds.Assignment_Title(id).Lazy(&c.Title)
	return &c
}

func (b *assignmentBuilder) Preload(rel builderWrapperI) *assignmentBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *assignmentBuilder) AgendaItem() *agendaItemBuilder {
	return &agendaItemBuilder{
		builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AgendaItemID",
			relField: "AgendaItem",
			conv:     func(p *AgendaItem) AgendaItem { return *p },
		},
	}
}

func (b *assignmentBuilder) AttachmentMeetingMediafileList() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AttachmentMeetingMediafileIDs",
			relField: "AttachmentMeetingMediafileList",
			many:     true,
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *assignmentBuilder) CandidateList() *assignmentCandidateBuilder {
	return &assignmentCandidateBuilder{
		builder: builder[assignmentCandidateBuilder, *assignmentCandidateBuilder, AssignmentCandidate, *AssignmentCandidate]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CandidateIDs",
			relField: "CandidateList",
			many:     true,
			conv:     func(p *AssignmentCandidate) AssignmentCandidate { return *p },
		},
	}
}

func (b *assignmentBuilder) HistoryEntryList() *historyEntryBuilder {
	return &historyEntryBuilder{
		builder: builder[historyEntryBuilder, *historyEntryBuilder, HistoryEntry, *HistoryEntry]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "HistoryEntryIDs",
			relField: "HistoryEntryList",
			many:     true,
			conv:     func(p *HistoryEntry) HistoryEntry { return *p },
		},
	}
}

func (b *assignmentBuilder) ListOfSpeakers() *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersID",
			relField: "ListOfSpeakers",
			conv:     func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

func (b *assignmentBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *assignmentBuilder) PollList() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollIDs",
			relField: "PollList",
			many:     true,
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (b *assignmentBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *assignmentBuilder) TagList() *tagBuilder {
	return &tagBuilder{
		builder: builder[tagBuilder, *tagBuilder, Tag, *Tag]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "TagIDs",
			relField: "TagList",
			many:     true,
			conv:     func(p *Tag) Tag { return *p },
		},
	}
}

func (r *Fetch) Assignment(ids ...int) *assignmentBuilder {
	return &assignmentBuilder{
		builder: builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Assignment) Assignment { return *p },
		},
	}
}

// AssignmentCandidate has all fields from assignment_candidate.
type AssignmentCandidate struct {
	AssignmentID  int
	ID            int
	MeetingID     int
	MeetingUserID dsfetch.Maybe[int]
	Weight        int
	Assignment    *Assignment
	Meeting       *Meeting
	MeetingUser   *dsfetch.Maybe[MeetingUser]
}

type assignmentCandidateBuilder struct {
	builder[assignmentCandidateBuilder, *assignmentCandidateBuilder, AssignmentCandidate, *AssignmentCandidate]
}

func (b *assignmentCandidateBuilder) lazy(ds *Fetch, idI any) *AssignmentCandidate {
	id := idI.(int)
	c := AssignmentCandidate{}
	ds.AssignmentCandidate_AssignmentID(id).Lazy(&c.AssignmentID)
	ds.AssignmentCandidate_ID(id).Lazy(&c.ID)
	ds.AssignmentCandidate_MeetingID(id).Lazy(&c.MeetingID)
	ds.AssignmentCandidate_MeetingUserID(id).Lazy(&c.MeetingUserID)
	ds.AssignmentCandidate_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *assignmentCandidateBuilder) Preload(rel builderWrapperI) *assignmentCandidateBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *assignmentCandidateBuilder) Assignment() *assignmentBuilder {
	return &assignmentBuilder{
		builder: builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AssignmentID",
			relField: "Assignment",
			conv:     func(p *Assignment) Assignment { return *p },
		},
	}
}

func (b *assignmentCandidateBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *assignmentCandidateBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (r *Fetch) AssignmentCandidate(ids ...int) *assignmentCandidateBuilder {
	return &assignmentCandidateBuilder{
		builder: builder[assignmentCandidateBuilder, *assignmentCandidateBuilder, AssignmentCandidate, *AssignmentCandidate]{
			ids:   ids,
			fetch: r,
			conv:  func(p *AssignmentCandidate) AssignmentCandidate { return *p },
		},
	}
}

// ChatGroup has all fields from chat_group.
type ChatGroup struct {
	ChatMessageIDs  []int
	ID              int
	MeetingID       int
	Name            string
	ReadGroupIDs    []int
	Weight          int
	WriteGroupIDs   []int
	ChatMessageList []ChatMessage
	Meeting         *Meeting
	ReadGroupList   []Group
	WriteGroupList  []Group
}

type chatGroupBuilder struct {
	builder[chatGroupBuilder, *chatGroupBuilder, ChatGroup, *ChatGroup]
}

func (b *chatGroupBuilder) lazy(ds *Fetch, idI any) *ChatGroup {
	id := idI.(int)
	c := ChatGroup{}
	ds.ChatGroup_ChatMessageIDs(id).Lazy(&c.ChatMessageIDs)
	ds.ChatGroup_ID(id).Lazy(&c.ID)
	ds.ChatGroup_MeetingID(id).Lazy(&c.MeetingID)
	ds.ChatGroup_Name(id).Lazy(&c.Name)
	ds.ChatGroup_ReadGroupIDs(id).Lazy(&c.ReadGroupIDs)
	ds.ChatGroup_Weight(id).Lazy(&c.Weight)
	ds.ChatGroup_WriteGroupIDs(id).Lazy(&c.WriteGroupIDs)
	return &c
}

func (b *chatGroupBuilder) Preload(rel builderWrapperI) *chatGroupBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *chatGroupBuilder) ChatMessageList() *chatMessageBuilder {
	return &chatMessageBuilder{
		builder: builder[chatMessageBuilder, *chatMessageBuilder, ChatMessage, *ChatMessage]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChatMessageIDs",
			relField: "ChatMessageList",
			many:     true,
			conv:     func(p *ChatMessage) ChatMessage { return *p },
		},
	}
}

func (b *chatGroupBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *chatGroupBuilder) ReadGroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ReadGroupIDs",
			relField: "ReadGroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *chatGroupBuilder) WriteGroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "WriteGroupIDs",
			relField: "WriteGroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (r *Fetch) ChatGroup(ids ...int) *chatGroupBuilder {
	return &chatGroupBuilder{
		builder: builder[chatGroupBuilder, *chatGroupBuilder, ChatGroup, *ChatGroup]{
			ids:   ids,
			fetch: r,
			conv:  func(p *ChatGroup) ChatGroup { return *p },
		},
	}
}

// ChatMessage has all fields from chat_message.
type ChatMessage struct {
	ChatGroupID   int
	Content       string
	Created       int
	ID            int
	MeetingID     int
	MeetingUserID dsfetch.Maybe[int]
	ChatGroup     *ChatGroup
	Meeting       *Meeting
	MeetingUser   *dsfetch.Maybe[MeetingUser]
}

type chatMessageBuilder struct {
	builder[chatMessageBuilder, *chatMessageBuilder, ChatMessage, *ChatMessage]
}

func (b *chatMessageBuilder) lazy(ds *Fetch, idI any) *ChatMessage {
	id := idI.(int)
	c := ChatMessage{}
	ds.ChatMessage_ChatGroupID(id).Lazy(&c.ChatGroupID)
	ds.ChatMessage_Content(id).Lazy(&c.Content)
	ds.ChatMessage_Created(id).Lazy(&c.Created)
	ds.ChatMessage_ID(id).Lazy(&c.ID)
	ds.ChatMessage_MeetingID(id).Lazy(&c.MeetingID)
	ds.ChatMessage_MeetingUserID(id).Lazy(&c.MeetingUserID)
	return &c
}

func (b *chatMessageBuilder) Preload(rel builderWrapperI) *chatMessageBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *chatMessageBuilder) ChatGroup() *chatGroupBuilder {
	return &chatGroupBuilder{
		builder: builder[chatGroupBuilder, *chatGroupBuilder, ChatGroup, *ChatGroup]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChatGroupID",
			relField: "ChatGroup",
			conv:     func(p *ChatGroup) ChatGroup { return *p },
		},
	}
}

func (b *chatMessageBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *chatMessageBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (r *Fetch) ChatMessage(ids ...int) *chatMessageBuilder {
	return &chatMessageBuilder{
		builder: builder[chatMessageBuilder, *chatMessageBuilder, ChatMessage, *ChatMessage]{
			ids:   ids,
			fetch: r,
			conv:  func(p *ChatMessage) ChatMessage { return *p },
		},
	}
}

// Committee has all fields from committee.
type Committee struct {
	AllChildIDs                         []int
	AllParentIDs                        []int
	ChildIDs                            []int
	DefaultMeetingID                    dsfetch.Maybe[int]
	Description                         string
	ExternalID                          string
	ForwardToCommitteeIDs               []int
	ID                                  int
	IDentityKey                         string
	ManagerIDs                          []int
	MeetingIDs                          []int
	Name                                string
	NativeUserIDs                       []int
	OrganizationID                      int
	OrganizationTagIDs                  []int
	ParentID                            dsfetch.Maybe[int]
	ReceiveForwardingsFromCommitteeIDs  []int
	UserIDs                             []int
	AllChildList                        []Committee
	AllParentList                       []Committee
	ChildList                           []Committee
	DefaultMeeting                      *dsfetch.Maybe[Meeting]
	ForwardToCommitteeList              []Committee
	ManagerList                         []User
	MeetingList                         []Meeting
	NativeUserList                      []User
	Organization                        *Organization
	OrganizationTagList                 []OrganizationTag
	Parent                              *dsfetch.Maybe[Committee]
	ReceiveForwardingsFromCommitteeList []Committee
	UserList                            []User
}

type committeeBuilder struct {
	builder[committeeBuilder, *committeeBuilder, Committee, *Committee]
}

func (b *committeeBuilder) lazy(ds *Fetch, idI any) *Committee {
	id := idI.(int)
	c := Committee{}
	ds.Committee_AllChildIDs(id).Lazy(&c.AllChildIDs)
	ds.Committee_AllParentIDs(id).Lazy(&c.AllParentIDs)
	ds.Committee_ChildIDs(id).Lazy(&c.ChildIDs)
	ds.Committee_DefaultMeetingID(id).Lazy(&c.DefaultMeetingID)
	ds.Committee_Description(id).Lazy(&c.Description)
	ds.Committee_ExternalID(id).Lazy(&c.ExternalID)
	ds.Committee_ForwardToCommitteeIDs(id).Lazy(&c.ForwardToCommitteeIDs)
	ds.Committee_ID(id).Lazy(&c.ID)
	ds.Committee_IDentityKey(id).Lazy(&c.IDentityKey)
	ds.Committee_ManagerIDs(id).Lazy(&c.ManagerIDs)
	ds.Committee_MeetingIDs(id).Lazy(&c.MeetingIDs)
	ds.Committee_Name(id).Lazy(&c.Name)
	ds.Committee_NativeUserIDs(id).Lazy(&c.NativeUserIDs)
	ds.Committee_OrganizationID(id).Lazy(&c.OrganizationID)
	ds.Committee_OrganizationTagIDs(id).Lazy(&c.OrganizationTagIDs)
	ds.Committee_ParentID(id).Lazy(&c.ParentID)
	ds.Committee_ReceiveForwardingsFromCommitteeIDs(id).Lazy(&c.ReceiveForwardingsFromCommitteeIDs)
	ds.Committee_UserIDs(id).Lazy(&c.UserIDs)
	return &c
}

func (b *committeeBuilder) Preload(rel builderWrapperI) *committeeBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *committeeBuilder) AllChildList() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AllChildIDs",
			relField: "AllChildList",
			many:     true,
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *committeeBuilder) AllParentList() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AllParentIDs",
			relField: "AllParentList",
			many:     true,
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *committeeBuilder) ChildList() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChildIDs",
			relField: "ChildList",
			many:     true,
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *committeeBuilder) DefaultMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultMeetingID",
			relField: "DefaultMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *committeeBuilder) ForwardToCommitteeList() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ForwardToCommitteeIDs",
			relField: "ForwardToCommitteeList",
			many:     true,
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *committeeBuilder) ManagerList() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ManagerIDs",
			relField: "ManagerList",
			many:     true,
			conv:     func(p *User) User { return *p },
		},
	}
}

func (b *committeeBuilder) MeetingList() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingIDs",
			relField: "MeetingList",
			many:     true,
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *committeeBuilder) NativeUserList() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "NativeUserIDs",
			relField: "NativeUserList",
			many:     true,
			conv:     func(p *User) User { return *p },
		},
	}
}

func (b *committeeBuilder) Organization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationID",
			relField: "Organization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (b *committeeBuilder) OrganizationTagList() *organizationTagBuilder {
	return &organizationTagBuilder{
		builder: builder[organizationTagBuilder, *organizationTagBuilder, OrganizationTag, *OrganizationTag]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationTagIDs",
			relField: "OrganizationTagList",
			many:     true,
			conv:     func(p *OrganizationTag) OrganizationTag { return *p },
		},
	}
}

func (b *committeeBuilder) Parent() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ParentID",
			relField: "Parent",
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *committeeBuilder) ReceiveForwardingsFromCommitteeList() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ReceiveForwardingsFromCommitteeIDs",
			relField: "ReceiveForwardingsFromCommitteeList",
			many:     true,
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *committeeBuilder) UserList() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UserIDs",
			relField: "UserList",
			many:     true,
			conv:     func(p *User) User { return *p },
		},
	}
}

func (r *Fetch) Committee(ids ...int) *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Committee) Committee { return *p },
		},
	}
}

// Gender has all fields from gender.
type Gender struct {
	ID             int
	Name           string
	OrganizationID int
	UserIDs        []int
	Organization   *Organization
	UserList       []User
}

type genderBuilder struct {
	builder[genderBuilder, *genderBuilder, Gender, *Gender]
}

func (b *genderBuilder) lazy(ds *Fetch, idI any) *Gender {
	id := idI.(int)
	c := Gender{}
	ds.Gender_ID(id).Lazy(&c.ID)
	ds.Gender_Name(id).Lazy(&c.Name)
	ds.Gender_OrganizationID(id).Lazy(&c.OrganizationID)
	ds.Gender_UserIDs(id).Lazy(&c.UserIDs)
	return &c
}

func (b *genderBuilder) Preload(rel builderWrapperI) *genderBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *genderBuilder) Organization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationID",
			relField: "Organization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (b *genderBuilder) UserList() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UserIDs",
			relField: "UserList",
			many:     true,
			conv:     func(p *User) User { return *p },
		},
	}
}

func (r *Fetch) Gender(ids ...int) *genderBuilder {
	return &genderBuilder{
		builder: builder[genderBuilder, *genderBuilder, Gender, *Gender]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Gender) Gender { return *p },
		},
	}
}

// Group has all fields from group.
type Group struct {
	AdminGroupForMeetingID                   dsfetch.Maybe[int]
	AnonymousGroupForMeetingID               dsfetch.Maybe[int]
	DefaultGroupForMeetingID                 dsfetch.Maybe[int]
	ExternalID                               string
	ID                                       int
	MeetingID                                int
	MeetingMediafileAccessGroupIDs           []int
	MeetingMediafileInheritedAccessGroupIDs  []int
	MeetingUserIDs                           []int
	Name                                     string
	Permissions                              []string
	PollIDs                                  []int
	ReadChatGroupIDs                         []int
	ReadCommentSectionIDs                    []int
	UsedInMeetingPollSettingIDs              []int
	Weight                                   int
	WriteChatGroupIDs                        []int
	WriteCommentSectionIDs                   []int
	AdminGroupForMeeting                     *dsfetch.Maybe[Meeting]
	AnonymousGroupForMeeting                 *dsfetch.Maybe[Meeting]
	DefaultGroupForMeeting                   *dsfetch.Maybe[Meeting]
	Meeting                                  *Meeting
	MeetingMediafileAccessGroupList          []MeetingMediafile
	MeetingMediafileInheritedAccessGroupList []MeetingMediafile
	MeetingUserList                          []MeetingUser
	PollList                                 []Poll
	ReadChatGroupList                        []ChatGroup
	ReadCommentSectionList                   []MotionCommentSection
	UsedInMeetingPollSettingList             []MeetingPollSetting
	WriteChatGroupList                       []ChatGroup
	WriteCommentSectionList                  []MotionCommentSection
}

type groupBuilder struct {
	builder[groupBuilder, *groupBuilder, Group, *Group]
}

func (b *groupBuilder) lazy(ds *Fetch, idI any) *Group {
	id := idI.(int)
	c := Group{}
	ds.Group_AdminGroupForMeetingID(id).Lazy(&c.AdminGroupForMeetingID)
	ds.Group_AnonymousGroupForMeetingID(id).Lazy(&c.AnonymousGroupForMeetingID)
	ds.Group_DefaultGroupForMeetingID(id).Lazy(&c.DefaultGroupForMeetingID)
	ds.Group_ExternalID(id).Lazy(&c.ExternalID)
	ds.Group_ID(id).Lazy(&c.ID)
	ds.Group_MeetingID(id).Lazy(&c.MeetingID)
	ds.Group_MeetingMediafileAccessGroupIDs(id).Lazy(&c.MeetingMediafileAccessGroupIDs)
	ds.Group_MeetingMediafileInheritedAccessGroupIDs(id).Lazy(&c.MeetingMediafileInheritedAccessGroupIDs)
	ds.Group_MeetingUserIDs(id).Lazy(&c.MeetingUserIDs)
	ds.Group_Name(id).Lazy(&c.Name)
	ds.Group_Permissions(id).Lazy(&c.Permissions)
	ds.Group_PollIDs(id).Lazy(&c.PollIDs)
	ds.Group_ReadChatGroupIDs(id).Lazy(&c.ReadChatGroupIDs)
	ds.Group_ReadCommentSectionIDs(id).Lazy(&c.ReadCommentSectionIDs)
	ds.Group_UsedInMeetingPollSettingIDs(id).Lazy(&c.UsedInMeetingPollSettingIDs)
	ds.Group_Weight(id).Lazy(&c.Weight)
	ds.Group_WriteChatGroupIDs(id).Lazy(&c.WriteChatGroupIDs)
	ds.Group_WriteCommentSectionIDs(id).Lazy(&c.WriteCommentSectionIDs)
	return &c
}

func (b *groupBuilder) Preload(rel builderWrapperI) *groupBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *groupBuilder) AdminGroupForMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AdminGroupForMeetingID",
			relField: "AdminGroupForMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *groupBuilder) AnonymousGroupForMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AnonymousGroupForMeetingID",
			relField: "AnonymousGroupForMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *groupBuilder) DefaultGroupForMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultGroupForMeetingID",
			relField: "DefaultGroupForMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *groupBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *groupBuilder) MeetingMediafileAccessGroupList() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingMediafileAccessGroupIDs",
			relField: "MeetingMediafileAccessGroupList",
			many:     true,
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *groupBuilder) MeetingMediafileInheritedAccessGroupList() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingMediafileInheritedAccessGroupIDs",
			relField: "MeetingMediafileInheritedAccessGroupList",
			many:     true,
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *groupBuilder) MeetingUserList() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserIDs",
			relField: "MeetingUserList",
			many:     true,
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *groupBuilder) PollList() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollIDs",
			relField: "PollList",
			many:     true,
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (b *groupBuilder) ReadChatGroupList() *chatGroupBuilder {
	return &chatGroupBuilder{
		builder: builder[chatGroupBuilder, *chatGroupBuilder, ChatGroup, *ChatGroup]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ReadChatGroupIDs",
			relField: "ReadChatGroupList",
			many:     true,
			conv:     func(p *ChatGroup) ChatGroup { return *p },
		},
	}
}

func (b *groupBuilder) ReadCommentSectionList() *motionCommentSectionBuilder {
	return &motionCommentSectionBuilder{
		builder: builder[motionCommentSectionBuilder, *motionCommentSectionBuilder, MotionCommentSection, *MotionCommentSection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ReadCommentSectionIDs",
			relField: "ReadCommentSectionList",
			many:     true,
			conv:     func(p *MotionCommentSection) MotionCommentSection { return *p },
		},
	}
}

func (b *groupBuilder) UsedInMeetingPollSettingList() *meetingPollSettingBuilder {
	return &meetingPollSettingBuilder{
		builder: builder[meetingPollSettingBuilder, *meetingPollSettingBuilder, MeetingPollSetting, *MeetingPollSetting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedInMeetingPollSettingIDs",
			relField: "UsedInMeetingPollSettingList",
			many:     true,
			conv:     func(p *MeetingPollSetting) MeetingPollSetting { return *p },
		},
	}
}

func (b *groupBuilder) WriteChatGroupList() *chatGroupBuilder {
	return &chatGroupBuilder{
		builder: builder[chatGroupBuilder, *chatGroupBuilder, ChatGroup, *ChatGroup]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "WriteChatGroupIDs",
			relField: "WriteChatGroupList",
			many:     true,
			conv:     func(p *ChatGroup) ChatGroup { return *p },
		},
	}
}

func (b *groupBuilder) WriteCommentSectionList() *motionCommentSectionBuilder {
	return &motionCommentSectionBuilder{
		builder: builder[motionCommentSectionBuilder, *motionCommentSectionBuilder, MotionCommentSection, *MotionCommentSection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "WriteCommentSectionIDs",
			relField: "WriteCommentSectionList",
			many:     true,
			conv:     func(p *MotionCommentSection) MotionCommentSection { return *p },
		},
	}
}

func (r *Fetch) Group(ids ...int) *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Group) Group { return *p },
		},
	}
}

// HistoryEntry has all fields from history_entry.
type HistoryEntry struct {
	Entries         []string
	ID              int
	MeetingID       dsfetch.Maybe[int]
	ModelID         dsfetch.Maybe[string]
	OriginalModelID string
	PositionID      int
	Meeting         *dsfetch.Maybe[Meeting]
	Model           HistoryEntryModelUnion
	Position        *HistoryPosition
}

type historyEntryBuilder struct {
	builder[historyEntryBuilder, *historyEntryBuilder, HistoryEntry, *HistoryEntry]
}

func (b *historyEntryBuilder) lazy(ds *Fetch, idI any) *HistoryEntry {
	id := idI.(int)
	c := HistoryEntry{}
	ds.HistoryEntry_Entries(id).Lazy(&c.Entries)
	ds.HistoryEntry_ID(id).Lazy(&c.ID)
	ds.HistoryEntry_MeetingID(id).Lazy(&c.MeetingID)
	ds.HistoryEntry_ModelID(id).Lazy(&c.ModelID)
	ds.HistoryEntry_OriginalModelID(id).Lazy(&c.OriginalModelID)
	ds.HistoryEntry_PositionID(id).Lazy(&c.PositionID)
	return &c
}

func (b *historyEntryBuilder) Preload(rel builderWrapperI) *historyEntryBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *historyEntryBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *historyEntryBuilder) Model() *historyEntryModelUnionBuilder {
	return &historyEntryModelUnionBuilder{
		builder: builder[historyEntryModelUnionBuilder, *historyEntryModelUnionBuilder, HistoryEntryModelUnion, HistoryEntryModelUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ModelID",
			relField: "Model",
			conv:     func(u HistoryEntryModelUnion) HistoryEntryModelUnion { return u },
		},
	}
}

type HistoryEntryModelUnion interface {
	isHistoryEntryModelUnion()
}

func (*Assignment) isHistoryEntryModelUnion() {}
func (*Motion) isHistoryEntryModelUnion()     {}
func (*Topic) isHistoryEntryModelUnion()      {}
func (*User) isHistoryEntryModelUnion()       {}

type historyEntryModelUnionBuilder struct {
	builder[historyEntryModelUnionBuilder, *historyEntryModelUnionBuilder, HistoryEntryModelUnion, HistoryEntryModelUnion]
}

func (b *historyEntryModelUnionBuilder) lazy(ds *Fetch, id any) HistoryEntryModelUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "assignment":
		builder := &assignmentBuilder{
			builder: builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]{
				fetch: ds,
				conv:  func(p *Assignment) Assignment { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "motion":
		builder := &motionBuilder{
			builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
				fetch: ds,
				conv:  func(p *Motion) Motion { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "topic":
		builder := &topicBuilder{
			builder: builder[topicBuilder, *topicBuilder, Topic, *Topic]{
				fetch: ds,
				conv:  func(p *Topic) Topic { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "user":
		builder := &userBuilder{
			builder: builder[userBuilder, *userBuilder, User, *User]{
				fetch: ds,
				conv:  func(p *User) User { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *historyEntryModelUnionBuilder) Preload(rel builderWrapperI) *historyEntryModelUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *historyEntryBuilder) Position() *historyPositionBuilder {
	return &historyPositionBuilder{
		builder: builder[historyPositionBuilder, *historyPositionBuilder, HistoryPosition, *HistoryPosition]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PositionID",
			relField: "Position",
			conv:     func(p *HistoryPosition) HistoryPosition { return *p },
		},
	}
}

func (r *Fetch) HistoryEntry(ids ...int) *historyEntryBuilder {
	return &historyEntryBuilder{
		builder: builder[historyEntryBuilder, *historyEntryBuilder, HistoryEntry, *HistoryEntry]{
			ids:   ids,
			fetch: r,
			conv:  func(p *HistoryEntry) HistoryEntry { return *p },
		},
	}
}

// HistoryPosition has all fields from history_position.
type HistoryPosition struct {
	EntryIDs       []int
	ID             int
	OriginalUserID int
	Timestamp      int
	UserID         dsfetch.Maybe[int]
	EntryList      []HistoryEntry
	User           *dsfetch.Maybe[User]
}

type historyPositionBuilder struct {
	builder[historyPositionBuilder, *historyPositionBuilder, HistoryPosition, *HistoryPosition]
}

func (b *historyPositionBuilder) lazy(ds *Fetch, idI any) *HistoryPosition {
	id := idI.(int)
	c := HistoryPosition{}
	ds.HistoryPosition_EntryIDs(id).Lazy(&c.EntryIDs)
	ds.HistoryPosition_ID(id).Lazy(&c.ID)
	ds.HistoryPosition_OriginalUserID(id).Lazy(&c.OriginalUserID)
	ds.HistoryPosition_Timestamp(id).Lazy(&c.Timestamp)
	ds.HistoryPosition_UserID(id).Lazy(&c.UserID)
	return &c
}

func (b *historyPositionBuilder) Preload(rel builderWrapperI) *historyPositionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *historyPositionBuilder) EntryList() *historyEntryBuilder {
	return &historyEntryBuilder{
		builder: builder[historyEntryBuilder, *historyEntryBuilder, HistoryEntry, *HistoryEntry]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "EntryIDs",
			relField: "EntryList",
			many:     true,
			conv:     func(p *HistoryEntry) HistoryEntry { return *p },
		},
	}
}

func (b *historyPositionBuilder) User() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UserID",
			relField: "User",
			conv:     func(p *User) User { return *p },
		},
	}
}

func (r *Fetch) HistoryPosition(ids ...int) *historyPositionBuilder {
	return &historyPositionBuilder{
		builder: builder[historyPositionBuilder, *historyPositionBuilder, HistoryPosition, *HistoryPosition]{
			ids:   ids,
			fetch: r,
			conv:  func(p *HistoryPosition) HistoryPosition { return *p },
		},
	}
}

// IDmCondition has all fields from idm_condition.
type IDmCondition struct {
	ID       int
	IDmField string
	MapperID int
	Regex    string
	Mapper   *IDmMapper
}

type iDmConditionBuilder struct {
	builder[iDmConditionBuilder, *iDmConditionBuilder, IDmCondition, *IDmCondition]
}

func (b *iDmConditionBuilder) lazy(ds *Fetch, idI any) *IDmCondition {
	id := idI.(int)
	c := IDmCondition{}
	ds.IDmCondition_ID(id).Lazy(&c.ID)
	ds.IDmCondition_IDmField(id).Lazy(&c.IDmField)
	ds.IDmCondition_MapperID(id).Lazy(&c.MapperID)
	ds.IDmCondition_Regex(id).Lazy(&c.Regex)
	return &c
}

func (b *iDmConditionBuilder) Preload(rel builderWrapperI) *iDmConditionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *iDmConditionBuilder) Mapper() *iDmMapperBuilder {
	return &iDmMapperBuilder{
		builder: builder[iDmMapperBuilder, *iDmMapperBuilder, IDmMapper, *IDmMapper]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MapperID",
			relField: "Mapper",
			conv:     func(p *IDmMapper) IDmMapper { return *p },
		},
	}
}

func (r *Fetch) IDmCondition(ids ...int) *iDmConditionBuilder {
	return &iDmConditionBuilder{
		builder: builder[iDmConditionBuilder, *iDmConditionBuilder, IDmCondition, *IDmCondition]{
			ids:   ids,
			fetch: r,
			conv:  func(p *IDmCondition) IDmCondition { return *p },
		},
	}
}

// IDmMapper has all fields from idm_mapper.
type IDmMapper struct {
	ConditionIDs     []int
	GroupExternalIDs []string
	ID               int
	MappingIDs       []int
	OrganizationID   int
	Weight           int
	ConditionList    []IDmCondition
	MappingList      []IDmMapping
	Organization     *Organization
}

type iDmMapperBuilder struct {
	builder[iDmMapperBuilder, *iDmMapperBuilder, IDmMapper, *IDmMapper]
}

func (b *iDmMapperBuilder) lazy(ds *Fetch, idI any) *IDmMapper {
	id := idI.(int)
	c := IDmMapper{}
	ds.IDmMapper_ConditionIDs(id).Lazy(&c.ConditionIDs)
	ds.IDmMapper_GroupExternalIDs(id).Lazy(&c.GroupExternalIDs)
	ds.IDmMapper_ID(id).Lazy(&c.ID)
	ds.IDmMapper_MappingIDs(id).Lazy(&c.MappingIDs)
	ds.IDmMapper_OrganizationID(id).Lazy(&c.OrganizationID)
	ds.IDmMapper_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *iDmMapperBuilder) Preload(rel builderWrapperI) *iDmMapperBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *iDmMapperBuilder) ConditionList() *iDmConditionBuilder {
	return &iDmConditionBuilder{
		builder: builder[iDmConditionBuilder, *iDmConditionBuilder, IDmCondition, *IDmCondition]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ConditionIDs",
			relField: "ConditionList",
			many:     true,
			conv:     func(p *IDmCondition) IDmCondition { return *p },
		},
	}
}

func (b *iDmMapperBuilder) MappingList() *iDmMappingBuilder {
	return &iDmMappingBuilder{
		builder: builder[iDmMappingBuilder, *iDmMappingBuilder, IDmMapping, *IDmMapping]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MappingIDs",
			relField: "MappingList",
			many:     true,
			conv:     func(p *IDmMapping) IDmMapping { return *p },
		},
	}
}

func (b *iDmMapperBuilder) Organization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationID",
			relField: "Organization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (r *Fetch) IDmMapper(ids ...int) *iDmMapperBuilder {
	return &iDmMapperBuilder{
		builder: builder[iDmMapperBuilder, *iDmMapperBuilder, IDmMapper, *IDmMapper]{
			ids:   ids,
			fetch: r,
			conv:  func(p *IDmMapper) IDmMapper { return *p },
		},
	}
}

// IDmMapping has all fields from idm_mapping.
type IDmMapping struct {
	AllowUpdate     bool
	DefaultValue    string
	ID              int
	IDmField        string
	MapperID        int
	OsField         dstypes.IDmMapping_OsField
	OverrideDefault bool
	Mapper          *IDmMapper
}

type iDmMappingBuilder struct {
	builder[iDmMappingBuilder, *iDmMappingBuilder, IDmMapping, *IDmMapping]
}

func (b *iDmMappingBuilder) lazy(ds *Fetch, idI any) *IDmMapping {
	id := idI.(int)
	c := IDmMapping{}
	ds.IDmMapping_AllowUpdate(id).Lazy(&c.AllowUpdate)
	ds.IDmMapping_DefaultValue(id).Lazy(&c.DefaultValue)
	ds.IDmMapping_ID(id).Lazy(&c.ID)
	ds.IDmMapping_IDmField(id).Lazy(&c.IDmField)
	ds.IDmMapping_MapperID(id).Lazy(&c.MapperID)
	ds.IDmMapping_OsField(id).Lazy(&c.OsField)
	ds.IDmMapping_OverrideDefault(id).Lazy(&c.OverrideDefault)
	return &c
}

func (b *iDmMappingBuilder) Preload(rel builderWrapperI) *iDmMappingBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *iDmMappingBuilder) Mapper() *iDmMapperBuilder {
	return &iDmMapperBuilder{
		builder: builder[iDmMapperBuilder, *iDmMapperBuilder, IDmMapper, *IDmMapper]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MapperID",
			relField: "Mapper",
			conv:     func(p *IDmMapper) IDmMapper { return *p },
		},
	}
}

func (r *Fetch) IDmMapping(ids ...int) *iDmMappingBuilder {
	return &iDmMappingBuilder{
		builder: builder[iDmMappingBuilder, *iDmMappingBuilder, IDmMapping, *IDmMapping]{
			ids:   ids,
			fetch: r,
			conv:  func(p *IDmMapping) IDmMapping { return *p },
		},
	}
}

// ImportPreview has all fields from import_preview.
type ImportPreview struct {
	Created int
	ID      int
	Name    dstypes.ImportPreview_Name
	Result  json.RawMessage
	State   dstypes.ImportPreview_State
}

type importPreviewBuilder struct {
	builder[importPreviewBuilder, *importPreviewBuilder, ImportPreview, *ImportPreview]
}

func (b *importPreviewBuilder) lazy(ds *Fetch, idI any) *ImportPreview {
	id := idI.(int)
	c := ImportPreview{}
	ds.ImportPreview_Created(id).Lazy(&c.Created)
	ds.ImportPreview_ID(id).Lazy(&c.ID)
	ds.ImportPreview_Name(id).Lazy(&c.Name)
	ds.ImportPreview_Result(id).Lazy(&c.Result)
	ds.ImportPreview_State(id).Lazy(&c.State)
	return &c
}

func (b *importPreviewBuilder) Preload(rel builderWrapperI) *importPreviewBuilder {
	b.builder.Preload(rel)
	return b
}

func (r *Fetch) ImportPreview(ids ...int) *importPreviewBuilder {
	return &importPreviewBuilder{
		builder: builder[importPreviewBuilder, *importPreviewBuilder, ImportPreview, *ImportPreview]{
			ids:   ids,
			fetch: r,
			conv:  func(p *ImportPreview) ImportPreview { return *p },
		},
	}
}

// ListOfSpeakers has all fields from list_of_speakers.
type ListOfSpeakers struct {
	Closed                           bool
	ContentObjectID                  string
	ID                               int
	MeetingID                        int
	ModeratorNotes                   string
	ProjectionIDs                    []int
	SequentialNumber                 int
	SpeakerIDs                       []int
	StructureLevelListOfSpeakersIDs  []int
	ContentObject                    ListOfSpeakersContentObjectUnion
	Meeting                          *Meeting
	ProjectionList                   []Projection
	SpeakerList                      []Speaker
	StructureLevelListOfSpeakersList []StructureLevelListOfSpeakers
}

type listOfSpeakersBuilder struct {
	builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]
}

func (b *listOfSpeakersBuilder) lazy(ds *Fetch, idI any) *ListOfSpeakers {
	id := idI.(int)
	c := ListOfSpeakers{}
	ds.ListOfSpeakers_Closed(id).Lazy(&c.Closed)
	ds.ListOfSpeakers_ContentObjectID(id).Lazy(&c.ContentObjectID)
	ds.ListOfSpeakers_ID(id).Lazy(&c.ID)
	ds.ListOfSpeakers_MeetingID(id).Lazy(&c.MeetingID)
	ds.ListOfSpeakers_ModeratorNotes(id).Lazy(&c.ModeratorNotes)
	ds.ListOfSpeakers_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.ListOfSpeakers_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.ListOfSpeakers_SpeakerIDs(id).Lazy(&c.SpeakerIDs)
	ds.ListOfSpeakers_StructureLevelListOfSpeakersIDs(id).Lazy(&c.StructureLevelListOfSpeakersIDs)
	return &c
}

func (b *listOfSpeakersBuilder) Preload(rel builderWrapperI) *listOfSpeakersBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *listOfSpeakersBuilder) ContentObject() *listOfSpeakersContentObjectUnionBuilder {
	return &listOfSpeakersContentObjectUnionBuilder{
		builder: builder[listOfSpeakersContentObjectUnionBuilder, *listOfSpeakersContentObjectUnionBuilder, ListOfSpeakersContentObjectUnion, ListOfSpeakersContentObjectUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ContentObjectID",
			relField: "ContentObject",
			conv:     func(u ListOfSpeakersContentObjectUnion) ListOfSpeakersContentObjectUnion { return u },
		},
	}
}

type ListOfSpeakersContentObjectUnion interface {
	isListOfSpeakersContentObjectUnion()
}

func (*Motion) isListOfSpeakersContentObjectUnion()           {}
func (*MotionBlock) isListOfSpeakersContentObjectUnion()      {}
func (*Assignment) isListOfSpeakersContentObjectUnion()       {}
func (*Topic) isListOfSpeakersContentObjectUnion()            {}
func (*MeetingMediafile) isListOfSpeakersContentObjectUnion() {}

type listOfSpeakersContentObjectUnionBuilder struct {
	builder[listOfSpeakersContentObjectUnionBuilder, *listOfSpeakersContentObjectUnionBuilder, ListOfSpeakersContentObjectUnion, ListOfSpeakersContentObjectUnion]
}

func (b *listOfSpeakersContentObjectUnionBuilder) lazy(ds *Fetch, id any) ListOfSpeakersContentObjectUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "motion":
		builder := &motionBuilder{
			builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
				fetch: ds,
				conv:  func(p *Motion) Motion { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "motion_block":
		builder := &motionBlockBuilder{
			builder: builder[motionBlockBuilder, *motionBlockBuilder, MotionBlock, *MotionBlock]{
				fetch: ds,
				conv:  func(p *MotionBlock) MotionBlock { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "assignment":
		builder := &assignmentBuilder{
			builder: builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]{
				fetch: ds,
				conv:  func(p *Assignment) Assignment { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "topic":
		builder := &topicBuilder{
			builder: builder[topicBuilder, *topicBuilder, Topic, *Topic]{
				fetch: ds,
				conv:  func(p *Topic) Topic { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "meeting_mediafile":
		builder := &meetingMediafileBuilder{
			builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
				fetch: ds,
				conv:  func(p *MeetingMediafile) MeetingMediafile { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *listOfSpeakersContentObjectUnionBuilder) Preload(rel builderWrapperI) *listOfSpeakersContentObjectUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *listOfSpeakersBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *listOfSpeakersBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *listOfSpeakersBuilder) SpeakerList() *speakerBuilder {
	return &speakerBuilder{
		builder: builder[speakerBuilder, *speakerBuilder, Speaker, *Speaker]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SpeakerIDs",
			relField: "SpeakerList",
			many:     true,
			conv:     func(p *Speaker) Speaker { return *p },
		},
	}
}

func (b *listOfSpeakersBuilder) StructureLevelListOfSpeakersList() *structureLevelListOfSpeakersBuilder {
	return &structureLevelListOfSpeakersBuilder{
		builder: builder[structureLevelListOfSpeakersBuilder, *structureLevelListOfSpeakersBuilder, StructureLevelListOfSpeakers, *StructureLevelListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StructureLevelListOfSpeakersIDs",
			relField: "StructureLevelListOfSpeakersList",
			many:     true,
			conv:     func(p *StructureLevelListOfSpeakers) StructureLevelListOfSpeakers { return *p },
		},
	}
}

func (r *Fetch) ListOfSpeakers(ids ...int) *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			ids:   ids,
			fetch: r,
			conv:  func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

// Mediafile has all fields from mediafile.
type Mediafile struct {
	ChildIDs                            []int
	CreateTimestamp                     int
	Filename                            string
	Filesize                            int
	ID                                  int
	IsDirectory                         bool
	MeetingMediafileIDs                 []int
	Mimetype                            string
	OwnerID                             string
	ParentID                            dsfetch.Maybe[int]
	PdfInformation                      json.RawMessage
	PublishedToMeetingsInOrganizationID dsfetch.Maybe[int]
	Title                               string
	Token                               string
	ChildList                           []Mediafile
	MeetingMediafileList                []MeetingMediafile
	Owner                               MediafileOwnerUnion
	Parent                              *dsfetch.Maybe[Mediafile]
	PublishedToMeetingsInOrganization   *dsfetch.Maybe[Organization]
}

type mediafileBuilder struct {
	builder[mediafileBuilder, *mediafileBuilder, Mediafile, *Mediafile]
}

func (b *mediafileBuilder) lazy(ds *Fetch, idI any) *Mediafile {
	id := idI.(int)
	c := Mediafile{}
	ds.Mediafile_ChildIDs(id).Lazy(&c.ChildIDs)
	ds.Mediafile_CreateTimestamp(id).Lazy(&c.CreateTimestamp)
	ds.Mediafile_Filename(id).Lazy(&c.Filename)
	ds.Mediafile_Filesize(id).Lazy(&c.Filesize)
	ds.Mediafile_ID(id).Lazy(&c.ID)
	ds.Mediafile_IsDirectory(id).Lazy(&c.IsDirectory)
	ds.Mediafile_MeetingMediafileIDs(id).Lazy(&c.MeetingMediafileIDs)
	ds.Mediafile_Mimetype(id).Lazy(&c.Mimetype)
	ds.Mediafile_OwnerID(id).Lazy(&c.OwnerID)
	ds.Mediafile_ParentID(id).Lazy(&c.ParentID)
	ds.Mediafile_PdfInformation(id).Lazy(&c.PdfInformation)
	ds.Mediafile_PublishedToMeetingsInOrganizationID(id).Lazy(&c.PublishedToMeetingsInOrganizationID)
	ds.Mediafile_Title(id).Lazy(&c.Title)
	ds.Mediafile_Token(id).Lazy(&c.Token)
	return &c
}

func (b *mediafileBuilder) Preload(rel builderWrapperI) *mediafileBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *mediafileBuilder) ChildList() *mediafileBuilder {
	return &mediafileBuilder{
		builder: builder[mediafileBuilder, *mediafileBuilder, Mediafile, *Mediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChildIDs",
			relField: "ChildList",
			many:     true,
			conv:     func(p *Mediafile) Mediafile { return *p },
		},
	}
}

func (b *mediafileBuilder) MeetingMediafileList() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingMediafileIDs",
			relField: "MeetingMediafileList",
			many:     true,
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *mediafileBuilder) Owner() *mediafileOwnerUnionBuilder {
	return &mediafileOwnerUnionBuilder{
		builder: builder[mediafileOwnerUnionBuilder, *mediafileOwnerUnionBuilder, MediafileOwnerUnion, MediafileOwnerUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OwnerID",
			relField: "Owner",
			conv:     func(u MediafileOwnerUnion) MediafileOwnerUnion { return u },
		},
	}
}

type MediafileOwnerUnion interface {
	isMediafileOwnerUnion()
}

func (*Meeting) isMediafileOwnerUnion()      {}
func (*Organization) isMediafileOwnerUnion() {}

type mediafileOwnerUnionBuilder struct {
	builder[mediafileOwnerUnionBuilder, *mediafileOwnerUnionBuilder, MediafileOwnerUnion, MediafileOwnerUnion]
}

func (b *mediafileOwnerUnionBuilder) lazy(ds *Fetch, id any) MediafileOwnerUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "meeting":
		builder := &meetingBuilder{
			builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
				fetch: ds,
				conv:  func(p *Meeting) Meeting { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "organization":
		builder := &organizationBuilder{
			builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
				fetch: ds,
				conv:  func(p *Organization) Organization { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *mediafileOwnerUnionBuilder) Preload(rel builderWrapperI) *mediafileOwnerUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *mediafileBuilder) Parent() *mediafileBuilder {
	return &mediafileBuilder{
		builder: builder[mediafileBuilder, *mediafileBuilder, Mediafile, *Mediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ParentID",
			relField: "Parent",
			conv:     func(p *Mediafile) Mediafile { return *p },
		},
	}
}

func (b *mediafileBuilder) PublishedToMeetingsInOrganization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PublishedToMeetingsInOrganizationID",
			relField: "PublishedToMeetingsInOrganization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (r *Fetch) Mediafile(ids ...int) *mediafileBuilder {
	return &mediafileBuilder{
		builder: builder[mediafileBuilder, *mediafileBuilder, Mediafile, *Mediafile]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Mediafile) Mediafile { return *p },
		},
	}
}

// Meeting has all fields from meeting.
type Meeting struct {
	AdminGroupID                                 dsfetch.Maybe[int]
	AgendaEnableNumbering                        bool
	AgendaItemCreation                           dstypes.Meeting_AgendaItemCreation
	AgendaItemIDs                                []int
	AgendaNewItemsDefaultVisibility              dstypes.Meeting_AgendaNewItemsDefaultVisibility
	AgendaNumberPrefix                           string
	AgendaNumeralSystem                          dstypes.Meeting_AgendaNumeralSystem
	AgendaShowInternalItemsOnProjector           bool
	AgendaShowSubtitles                          bool
	AgendaShowTopicNavigationOnDetailView        bool
	AllProjectionIDs                             []int
	AnonymousGroupID                             dsfetch.Maybe[int]
	ApplauseEnable                               bool
	ApplauseMaxAmount                            int
	ApplauseMinAmount                            int
	ApplauseParticleImageUrl                     string
	ApplauseShowLevel                            bool
	ApplauseTimeout                              int
	ApplauseType                                 dstypes.Meeting_ApplauseType
	AssignmentCandidateIDs                       []int
	AssignmentIDs                                []int
	AssignmentPollAddCandidatesToListOfSpeakers  bool
	AssignmentPollConfigID                       dsfetch.Maybe[int]
	AssignmentsExportPreamble                    string
	AssignmentsExportTitle                       string
	ChatGroupIDs                                 []int
	ChatMessageIDs                               []int
	CommitteeID                                  int
	ConferenceAutoConnect                        bool
	ConferenceAutoConnectNextSpeakers            int
	ConferenceEnableHelpdesk                     bool
	ConferenceLosRestriction                     bool
	ConferenceOpenMicrophone                     bool
	ConferenceOpenVideo                          bool
	ConferenceShow                               bool
	ConferenceStreamPosterUrl                    string
	ConferenceStreamUrl                          string
	CustomTranslations                           json.RawMessage
	DefaultGroupID                               int
	DefaultMeetingForCommitteeID                 dsfetch.Maybe[int]
	DefaultProjectorAgendaItemListIDs            []int
	DefaultProjectorAmendmentIDs                 []int
	DefaultProjectorAssignmentIDs                []int
	DefaultProjectorAssignmentPollIDs            []int
	DefaultProjectorCountdownIDs                 []int
	DefaultProjectorCurrentLosIDs                []int
	DefaultProjectorListOfSpeakersIDs            []int
	DefaultProjectorMediafileIDs                 []int
	DefaultProjectorMessageIDs                   []int
	DefaultProjectorMotionBlockIDs               []int
	DefaultProjectorMotionIDs                    []int
	DefaultProjectorMotionPollIDs                []int
	DefaultProjectorTopicIDs                     []int
	DefaultProjectorTopicPollIDs                 []int
	Description                                  string
	EnableAnonymous                              bool
	EnableIDmMatching                            bool
	EndTime                                      int
	ExportCsvEncoding                            dstypes.Meeting_ExportCsvEncoding
	ExportCsvSeparator                           string
	ExportPdfFontsize                            int
	ExportPdfLineHeight                          float64
	ExportPdfPageMarginBottom                    int
	ExportPdfPageMarginLeft                      int
	ExportPdfPageMarginRight                     int
	ExportPdfPageMarginTop                       int
	ExportPdfPagenumberAlignment                 dstypes.Meeting_ExportPdfPagenumberAlignment
	ExportPdfPagesize                            dstypes.Meeting_ExportPdfPagesize
	ExternalID                                   string
	FontBoldID                                   dsfetch.Maybe[int]
	FontBoldItalicID                             dsfetch.Maybe[int]
	FontChyronSpeakerNameID                      dsfetch.Maybe[int]
	FontItalicID                                 dsfetch.Maybe[int]
	FontMonospaceID                              dsfetch.Maybe[int]
	FontProjectorH1ID                            dsfetch.Maybe[int]
	FontProjectorH2ID                            dsfetch.Maybe[int]
	FontRegularID                                dsfetch.Maybe[int]
	ForwardedMotionIDs                           []int
	GroupIDs                                     []int
	ID                                           int
	ImportedAt                                   int
	IsActiveInOrganizationID                     dsfetch.Maybe[int]
	IsArchivedInOrganizationID                   dsfetch.Maybe[int]
	JitsiDomain                                  string
	JitsiRoomName                                string
	JitsiRoomPassword                            string
	Language                                     dstypes.Languages
	ListOfSpeakersAllowMultipleSpeakers          bool
	ListOfSpeakersAmountLastOnProjector          int
	ListOfSpeakersAmountNextOnProjector          int
	ListOfSpeakersCanCreatePointOfOrderForOthers bool
	ListOfSpeakersCanSetContributionSelf         bool
	ListOfSpeakersClosingDisablesPointOfOrder    bool
	ListOfSpeakersCountdownID                    dsfetch.Maybe[int]
	ListOfSpeakersCoupleCountdown                bool
	ListOfSpeakersDefaultStructureLevelTime      int
	ListOfSpeakersEnableInterposedQuestion       bool
	ListOfSpeakersEnablePointOfOrderCategories   bool
	ListOfSpeakersEnablePointOfOrderSpeakers     bool
	ListOfSpeakersEnableProContraSpeech          bool
	ListOfSpeakersHideContributionCount          bool
	ListOfSpeakersIDs                            []int
	ListOfSpeakersInitiallyClosed                bool
	ListOfSpeakersInterventionTime               int
	ListOfSpeakersPresentUsersOnly               bool
	ListOfSpeakersShowAmountOfSpeakersOnSlide    bool
	ListOfSpeakersShowFirstContribution          bool
	ListOfSpeakersSpeakerNoteForEveryone         bool
	Location                                     string
	LockedFromInside                             bool
	LogoPdfBallotPaperID                         dsfetch.Maybe[int]
	LogoPdfFooterLID                             dsfetch.Maybe[int]
	LogoPdfFooterRID                             dsfetch.Maybe[int]
	LogoPdfHeaderLID                             dsfetch.Maybe[int]
	LogoPdfHeaderRID                             dsfetch.Maybe[int]
	LogoProjectorHeaderID                        dsfetch.Maybe[int]
	LogoProjectorMainID                          dsfetch.Maybe[int]
	LogoWebHeaderID                              dsfetch.Maybe[int]
	MediafileIDs                                 []int
	MeetingMediafileIDs                          []int
	MeetingUserIDs                               []int
	MotionBlockIDs                               []int
	MotionCategoryIDs                            []int
	MotionChangeRecommendationIDs                []int
	MotionCommentIDs                             []int
	MotionCommentSectionIDs                      []int
	MotionEditorIDs                              []int
	MotionIDs                                    []int
	MotionPollConfigID                           dsfetch.Maybe[int]
	MotionStateIDs                               []int
	MotionSubmitterIDs                           []int
	MotionSupporterIDs                           []int
	MotionWorkflowIDs                            []int
	MotionWorkingGroupSpeakerIDs                 []int
	MotionsAmendmentsEnabled                     bool
	MotionsAmendmentsInMainList                  bool
	MotionsAmendmentsMultipleParagraphs          bool
	MotionsAmendmentsOfAmendments                bool
	MotionsAmendmentsPrefix                      string
	MotionsAmendmentsTextMode                    dstypes.Meeting_MotionsAmendmentsTextMode
	MotionsBlockSlideColumns                     int
	MotionsCreateEnableAdditionalSubmitterText   bool
	MotionsDefaultAmendmentWorkflowID            int
	MotionsDefaultLineNumbering                  dstypes.Meeting_MotionsDefaultLineNumbering
	MotionsDefaultSorting                        dstypes.Meeting_MotionsDefaultSorting
	MotionsDefaultWorkflowID                     int
	MotionsEnableConsultationSequence            bool
	MotionsEnableEditor                          bool
	MotionsEnableOriginMotionDisplay             bool
	MotionsEnableReasonOnProjector               bool
	MotionsEnableRecommendationOnProjector       bool
	MotionsEnableRestrictedEditorForManager      bool
	MotionsEnableRestrictedEditorForNonManager   bool
	MotionsEnableSideboxOnProjector              bool
	MotionsEnableTextOnProjector                 bool
	MotionsEnableWorkingGroupSpeaker             bool
	MotionsExportFollowRecommendation            bool
	MotionsExportPreamble                        string
	MotionsExportSubmitterRecommendation         bool
	MotionsExportTitle                           string
	MotionsHideMetadataBackground                bool
	MotionsLineLength                            int
	MotionsNumberMinDigits                       int
	MotionsNumberType                            dstypes.Meeting_MotionsNumberType
	MotionsNumberWithBlank                       bool
	MotionsOriginMotionToggleDefault             bool
	MotionsPreamble                              string
	MotionsReasonRequired                        bool
	MotionsRecommendationTextMode                dstypes.Meeting_MotionsRecommendationTextMode
	MotionsRecommendationsBy                     string
	MotionsShowReferringMotions                  bool
	MotionsShowSequentialNumber                  bool
	MotionsSupportersMinAmount                   int
	Name                                         string
	OrganizationTagIDs                           []int
	PersonalNoteIDs                              []int
	PointOfOrderCategoryIDs                      []int
	PollCountdownID                              dsfetch.Maybe[int]
	PollCoupleCountdown                          bool
	PollIDs                                      []int
	PollProjectionMaxColumns                     int
	PollProjectionNameOrderFirst                 dstypes.Meeting_PollProjectionNameOrderFirst
	PollSettingIDs                               []int
	PresentUserIDs                               []int
	ProjectionIDs                                []int
	ProjectorCountdownDefaultTime                int
	ProjectorCountdownIDs                        []int
	ProjectorCountdownWarningTime                int
	ProjectorIDs                                 []int
	ProjectorMessageIDs                          []int
	ReferenceProjectorID                         int
	RelevantHistoryEntryIDs                      []int
	SpeakerIDs                                   []int
	StartTime                                    int
	StructureLevelIDs                            []int
	StructureLevelListOfSpeakersIDs              []int
	TagIDs                                       []int
	TemplateForOrganizationID                    dsfetch.Maybe[int]
	TimeZone                                     string
	TopicIDs                                     []int
	TopicPollConfigID                            dsfetch.Maybe[int]
	UserIDs                                      []int
	UsersAllowSelfSetPresent                     bool
	UsersEmailBody                               string
	UsersEmailReplyto                            string
	UsersEmailSender                             string
	UsersEmailSubject                            string
	UsersEnablePresenceView                      bool
	UsersEnableVoteDelegations                   bool
	UsersEnableVoteWeight                        bool
	UsersForbidDelegatorAsSubmitter              bool
	UsersForbidDelegatorAsSupporter              bool
	UsersForbidDelegatorInListOfSpeakers         bool
	UsersForbidDelegatorToVote                   bool
	UsersPdfWelcometext                          string
	UsersPdfWelcometitle                         string
	UsersPdfWlanEncryption                       dstypes.Meeting_UsersPdfWlanEncryption
	UsersPdfWlanPassword                         string
	UsersPdfWlanSsid                             string
	UsersVoteDelegationsMaxAmount                int
	WelcomeText                                  string
	WelcomeTitle                                 string
	AdminGroup                                   *dsfetch.Maybe[Group]
	AgendaItemList                               []AgendaItem
	AllProjectionList                            []Projection
	AnonymousGroup                               *dsfetch.Maybe[Group]
	AssignmentCandidateList                      []AssignmentCandidate
	AssignmentList                               []Assignment
	AssignmentPollConfig                         *dsfetch.Maybe[MeetingPollSetting]
	ChatGroupList                                []ChatGroup
	ChatMessageList                              []ChatMessage
	Committee                                    *Committee
	DefaultGroup                                 *Group
	DefaultMeetingForCommittee                   *dsfetch.Maybe[Committee]
	DefaultProjectorAgendaItemListList           []Projector
	DefaultProjectorAmendmentList                []Projector
	DefaultProjectorAssignmentList               []Projector
	DefaultProjectorAssignmentPollList           []Projector
	DefaultProjectorCountdownList                []Projector
	DefaultProjectorCurrentLosList               []Projector
	DefaultProjectorListOfSpeakersList           []Projector
	DefaultProjectorMediafileList                []Projector
	DefaultProjectorMessageList                  []Projector
	DefaultProjectorMotionBlockList              []Projector
	DefaultProjectorMotionList                   []Projector
	DefaultProjectorMotionPollList               []Projector
	DefaultProjectorTopicList                    []Projector
	DefaultProjectorTopicPollList                []Projector
	FontBold                                     *dsfetch.Maybe[MeetingMediafile]
	FontBoldItalic                               *dsfetch.Maybe[MeetingMediafile]
	FontChyronSpeakerName                        *dsfetch.Maybe[MeetingMediafile]
	FontItalic                                   *dsfetch.Maybe[MeetingMediafile]
	FontMonospace                                *dsfetch.Maybe[MeetingMediafile]
	FontProjectorH1                              *dsfetch.Maybe[MeetingMediafile]
	FontProjectorH2                              *dsfetch.Maybe[MeetingMediafile]
	FontRegular                                  *dsfetch.Maybe[MeetingMediafile]
	ForwardedMotionList                          []Motion
	GroupList                                    []Group
	IsActiveInOrganization                       *dsfetch.Maybe[Organization]
	IsArchivedInOrganization                     *dsfetch.Maybe[Organization]
	ListOfSpeakersCountdown                      *dsfetch.Maybe[ProjectorCountdown]
	ListOfSpeakersList                           []ListOfSpeakers
	LogoPdfBallotPaper                           *dsfetch.Maybe[MeetingMediafile]
	LogoPdfFooterL                               *dsfetch.Maybe[MeetingMediafile]
	LogoPdfFooterR                               *dsfetch.Maybe[MeetingMediafile]
	LogoPdfHeaderL                               *dsfetch.Maybe[MeetingMediafile]
	LogoPdfHeaderR                               *dsfetch.Maybe[MeetingMediafile]
	LogoProjectorHeader                          *dsfetch.Maybe[MeetingMediafile]
	LogoProjectorMain                            *dsfetch.Maybe[MeetingMediafile]
	LogoWebHeader                                *dsfetch.Maybe[MeetingMediafile]
	MediafileList                                []Mediafile
	MeetingMediafileList                         []MeetingMediafile
	MeetingUserList                              []MeetingUser
	MotionBlockList                              []MotionBlock
	MotionCategoryList                           []MotionCategory
	MotionChangeRecommendationList               []MotionChangeRecommendation
	MotionCommentList                            []MotionComment
	MotionCommentSectionList                     []MotionCommentSection
	MotionEditorList                             []MotionEditor
	MotionList                                   []Motion
	MotionPollConfig                             *dsfetch.Maybe[MeetingPollSetting]
	MotionStateList                              []MotionState
	MotionSubmitterList                          []MotionSubmitter
	MotionSupporterList                          []MotionSupporter
	MotionWorkflowList                           []MotionWorkflow
	MotionWorkingGroupSpeakerList                []MotionWorkingGroupSpeaker
	MotionsDefaultAmendmentWorkflow              *MotionWorkflow
	MotionsDefaultWorkflow                       *MotionWorkflow
	OrganizationTagList                          []OrganizationTag
	PersonalNoteList                             []PersonalNote
	PointOfOrderCategoryList                     []PointOfOrderCategory
	PollCountdown                                *dsfetch.Maybe[ProjectorCountdown]
	PollList                                     []Poll
	PollSettingList                              []MeetingPollSetting
	PresentUserList                              []User
	ProjectionList                               []Projection
	ProjectorCountdownList                       []ProjectorCountdown
	ProjectorList                                []Projector
	ProjectorMessageList                         []ProjectorMessage
	ReferenceProjector                           *Projector
	RelevantHistoryEntryList                     []HistoryEntry
	SpeakerList                                  []Speaker
	StructureLevelList                           []StructureLevel
	StructureLevelListOfSpeakersList             []StructureLevelListOfSpeakers
	TagList                                      []Tag
	TemplateForOrganization                      *dsfetch.Maybe[Organization]
	TopicList                                    []Topic
	TopicPollConfig                              *dsfetch.Maybe[MeetingPollSetting]
	UserList                                     []User
}

type meetingBuilder struct {
	builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]
}

func (b *meetingBuilder) lazy(ds *Fetch, idI any) *Meeting {
	id := idI.(int)
	c := Meeting{}
	ds.Meeting_AdminGroupID(id).Lazy(&c.AdminGroupID)
	ds.Meeting_AgendaEnableNumbering(id).Lazy(&c.AgendaEnableNumbering)
	ds.Meeting_AgendaItemCreation(id).Lazy(&c.AgendaItemCreation)
	ds.Meeting_AgendaItemIDs(id).Lazy(&c.AgendaItemIDs)
	ds.Meeting_AgendaNewItemsDefaultVisibility(id).Lazy(&c.AgendaNewItemsDefaultVisibility)
	ds.Meeting_AgendaNumberPrefix(id).Lazy(&c.AgendaNumberPrefix)
	ds.Meeting_AgendaNumeralSystem(id).Lazy(&c.AgendaNumeralSystem)
	ds.Meeting_AgendaShowInternalItemsOnProjector(id).Lazy(&c.AgendaShowInternalItemsOnProjector)
	ds.Meeting_AgendaShowSubtitles(id).Lazy(&c.AgendaShowSubtitles)
	ds.Meeting_AgendaShowTopicNavigationOnDetailView(id).Lazy(&c.AgendaShowTopicNavigationOnDetailView)
	ds.Meeting_AllProjectionIDs(id).Lazy(&c.AllProjectionIDs)
	ds.Meeting_AnonymousGroupID(id).Lazy(&c.AnonymousGroupID)
	ds.Meeting_ApplauseEnable(id).Lazy(&c.ApplauseEnable)
	ds.Meeting_ApplauseMaxAmount(id).Lazy(&c.ApplauseMaxAmount)
	ds.Meeting_ApplauseMinAmount(id).Lazy(&c.ApplauseMinAmount)
	ds.Meeting_ApplauseParticleImageUrl(id).Lazy(&c.ApplauseParticleImageUrl)
	ds.Meeting_ApplauseShowLevel(id).Lazy(&c.ApplauseShowLevel)
	ds.Meeting_ApplauseTimeout(id).Lazy(&c.ApplauseTimeout)
	ds.Meeting_ApplauseType(id).Lazy(&c.ApplauseType)
	ds.Meeting_AssignmentCandidateIDs(id).Lazy(&c.AssignmentCandidateIDs)
	ds.Meeting_AssignmentIDs(id).Lazy(&c.AssignmentIDs)
	ds.Meeting_AssignmentPollAddCandidatesToListOfSpeakers(id).Lazy(&c.AssignmentPollAddCandidatesToListOfSpeakers)
	ds.Meeting_AssignmentPollConfigID(id).Lazy(&c.AssignmentPollConfigID)
	ds.Meeting_AssignmentsExportPreamble(id).Lazy(&c.AssignmentsExportPreamble)
	ds.Meeting_AssignmentsExportTitle(id).Lazy(&c.AssignmentsExportTitle)
	ds.Meeting_ChatGroupIDs(id).Lazy(&c.ChatGroupIDs)
	ds.Meeting_ChatMessageIDs(id).Lazy(&c.ChatMessageIDs)
	ds.Meeting_CommitteeID(id).Lazy(&c.CommitteeID)
	ds.Meeting_ConferenceAutoConnect(id).Lazy(&c.ConferenceAutoConnect)
	ds.Meeting_ConferenceAutoConnectNextSpeakers(id).Lazy(&c.ConferenceAutoConnectNextSpeakers)
	ds.Meeting_ConferenceEnableHelpdesk(id).Lazy(&c.ConferenceEnableHelpdesk)
	ds.Meeting_ConferenceLosRestriction(id).Lazy(&c.ConferenceLosRestriction)
	ds.Meeting_ConferenceOpenMicrophone(id).Lazy(&c.ConferenceOpenMicrophone)
	ds.Meeting_ConferenceOpenVideo(id).Lazy(&c.ConferenceOpenVideo)
	ds.Meeting_ConferenceShow(id).Lazy(&c.ConferenceShow)
	ds.Meeting_ConferenceStreamPosterUrl(id).Lazy(&c.ConferenceStreamPosterUrl)
	ds.Meeting_ConferenceStreamUrl(id).Lazy(&c.ConferenceStreamUrl)
	ds.Meeting_CustomTranslations(id).Lazy(&c.CustomTranslations)
	ds.Meeting_DefaultGroupID(id).Lazy(&c.DefaultGroupID)
	ds.Meeting_DefaultMeetingForCommitteeID(id).Lazy(&c.DefaultMeetingForCommitteeID)
	ds.Meeting_DefaultProjectorAgendaItemListIDs(id).Lazy(&c.DefaultProjectorAgendaItemListIDs)
	ds.Meeting_DefaultProjectorAmendmentIDs(id).Lazy(&c.DefaultProjectorAmendmentIDs)
	ds.Meeting_DefaultProjectorAssignmentIDs(id).Lazy(&c.DefaultProjectorAssignmentIDs)
	ds.Meeting_DefaultProjectorAssignmentPollIDs(id).Lazy(&c.DefaultProjectorAssignmentPollIDs)
	ds.Meeting_DefaultProjectorCountdownIDs(id).Lazy(&c.DefaultProjectorCountdownIDs)
	ds.Meeting_DefaultProjectorCurrentLosIDs(id).Lazy(&c.DefaultProjectorCurrentLosIDs)
	ds.Meeting_DefaultProjectorListOfSpeakersIDs(id).Lazy(&c.DefaultProjectorListOfSpeakersIDs)
	ds.Meeting_DefaultProjectorMediafileIDs(id).Lazy(&c.DefaultProjectorMediafileIDs)
	ds.Meeting_DefaultProjectorMessageIDs(id).Lazy(&c.DefaultProjectorMessageIDs)
	ds.Meeting_DefaultProjectorMotionBlockIDs(id).Lazy(&c.DefaultProjectorMotionBlockIDs)
	ds.Meeting_DefaultProjectorMotionIDs(id).Lazy(&c.DefaultProjectorMotionIDs)
	ds.Meeting_DefaultProjectorMotionPollIDs(id).Lazy(&c.DefaultProjectorMotionPollIDs)
	ds.Meeting_DefaultProjectorTopicIDs(id).Lazy(&c.DefaultProjectorTopicIDs)
	ds.Meeting_DefaultProjectorTopicPollIDs(id).Lazy(&c.DefaultProjectorTopicPollIDs)
	ds.Meeting_Description(id).Lazy(&c.Description)
	ds.Meeting_EnableAnonymous(id).Lazy(&c.EnableAnonymous)
	ds.Meeting_EnableIDmMatching(id).Lazy(&c.EnableIDmMatching)
	ds.Meeting_EndTime(id).Lazy(&c.EndTime)
	ds.Meeting_ExportCsvEncoding(id).Lazy(&c.ExportCsvEncoding)
	ds.Meeting_ExportCsvSeparator(id).Lazy(&c.ExportCsvSeparator)
	ds.Meeting_ExportPdfFontsize(id).Lazy(&c.ExportPdfFontsize)
	ds.Meeting_ExportPdfLineHeight(id).Lazy(&c.ExportPdfLineHeight)
	ds.Meeting_ExportPdfPageMarginBottom(id).Lazy(&c.ExportPdfPageMarginBottom)
	ds.Meeting_ExportPdfPageMarginLeft(id).Lazy(&c.ExportPdfPageMarginLeft)
	ds.Meeting_ExportPdfPageMarginRight(id).Lazy(&c.ExportPdfPageMarginRight)
	ds.Meeting_ExportPdfPageMarginTop(id).Lazy(&c.ExportPdfPageMarginTop)
	ds.Meeting_ExportPdfPagenumberAlignment(id).Lazy(&c.ExportPdfPagenumberAlignment)
	ds.Meeting_ExportPdfPagesize(id).Lazy(&c.ExportPdfPagesize)
	ds.Meeting_ExternalID(id).Lazy(&c.ExternalID)
	ds.Meeting_FontBoldID(id).Lazy(&c.FontBoldID)
	ds.Meeting_FontBoldItalicID(id).Lazy(&c.FontBoldItalicID)
	ds.Meeting_FontChyronSpeakerNameID(id).Lazy(&c.FontChyronSpeakerNameID)
	ds.Meeting_FontItalicID(id).Lazy(&c.FontItalicID)
	ds.Meeting_FontMonospaceID(id).Lazy(&c.FontMonospaceID)
	ds.Meeting_FontProjectorH1ID(id).Lazy(&c.FontProjectorH1ID)
	ds.Meeting_FontProjectorH2ID(id).Lazy(&c.FontProjectorH2ID)
	ds.Meeting_FontRegularID(id).Lazy(&c.FontRegularID)
	ds.Meeting_ForwardedMotionIDs(id).Lazy(&c.ForwardedMotionIDs)
	ds.Meeting_GroupIDs(id).Lazy(&c.GroupIDs)
	ds.Meeting_ID(id).Lazy(&c.ID)
	ds.Meeting_ImportedAt(id).Lazy(&c.ImportedAt)
	ds.Meeting_IsActiveInOrganizationID(id).Lazy(&c.IsActiveInOrganizationID)
	ds.Meeting_IsArchivedInOrganizationID(id).Lazy(&c.IsArchivedInOrganizationID)
	ds.Meeting_JitsiDomain(id).Lazy(&c.JitsiDomain)
	ds.Meeting_JitsiRoomName(id).Lazy(&c.JitsiRoomName)
	ds.Meeting_JitsiRoomPassword(id).Lazy(&c.JitsiRoomPassword)
	ds.Meeting_Language(id).Lazy(&c.Language)
	ds.Meeting_ListOfSpeakersAllowMultipleSpeakers(id).Lazy(&c.ListOfSpeakersAllowMultipleSpeakers)
	ds.Meeting_ListOfSpeakersAmountLastOnProjector(id).Lazy(&c.ListOfSpeakersAmountLastOnProjector)
	ds.Meeting_ListOfSpeakersAmountNextOnProjector(id).Lazy(&c.ListOfSpeakersAmountNextOnProjector)
	ds.Meeting_ListOfSpeakersCanCreatePointOfOrderForOthers(id).Lazy(&c.ListOfSpeakersCanCreatePointOfOrderForOthers)
	ds.Meeting_ListOfSpeakersCanSetContributionSelf(id).Lazy(&c.ListOfSpeakersCanSetContributionSelf)
	ds.Meeting_ListOfSpeakersClosingDisablesPointOfOrder(id).Lazy(&c.ListOfSpeakersClosingDisablesPointOfOrder)
	ds.Meeting_ListOfSpeakersCountdownID(id).Lazy(&c.ListOfSpeakersCountdownID)
	ds.Meeting_ListOfSpeakersCoupleCountdown(id).Lazy(&c.ListOfSpeakersCoupleCountdown)
	ds.Meeting_ListOfSpeakersDefaultStructureLevelTime(id).Lazy(&c.ListOfSpeakersDefaultStructureLevelTime)
	ds.Meeting_ListOfSpeakersEnableInterposedQuestion(id).Lazy(&c.ListOfSpeakersEnableInterposedQuestion)
	ds.Meeting_ListOfSpeakersEnablePointOfOrderCategories(id).Lazy(&c.ListOfSpeakersEnablePointOfOrderCategories)
	ds.Meeting_ListOfSpeakersEnablePointOfOrderSpeakers(id).Lazy(&c.ListOfSpeakersEnablePointOfOrderSpeakers)
	ds.Meeting_ListOfSpeakersEnableProContraSpeech(id).Lazy(&c.ListOfSpeakersEnableProContraSpeech)
	ds.Meeting_ListOfSpeakersHideContributionCount(id).Lazy(&c.ListOfSpeakersHideContributionCount)
	ds.Meeting_ListOfSpeakersIDs(id).Lazy(&c.ListOfSpeakersIDs)
	ds.Meeting_ListOfSpeakersInitiallyClosed(id).Lazy(&c.ListOfSpeakersInitiallyClosed)
	ds.Meeting_ListOfSpeakersInterventionTime(id).Lazy(&c.ListOfSpeakersInterventionTime)
	ds.Meeting_ListOfSpeakersPresentUsersOnly(id).Lazy(&c.ListOfSpeakersPresentUsersOnly)
	ds.Meeting_ListOfSpeakersShowAmountOfSpeakersOnSlide(id).Lazy(&c.ListOfSpeakersShowAmountOfSpeakersOnSlide)
	ds.Meeting_ListOfSpeakersShowFirstContribution(id).Lazy(&c.ListOfSpeakersShowFirstContribution)
	ds.Meeting_ListOfSpeakersSpeakerNoteForEveryone(id).Lazy(&c.ListOfSpeakersSpeakerNoteForEveryone)
	ds.Meeting_Location(id).Lazy(&c.Location)
	ds.Meeting_LockedFromInside(id).Lazy(&c.LockedFromInside)
	ds.Meeting_LogoPdfBallotPaperID(id).Lazy(&c.LogoPdfBallotPaperID)
	ds.Meeting_LogoPdfFooterLID(id).Lazy(&c.LogoPdfFooterLID)
	ds.Meeting_LogoPdfFooterRID(id).Lazy(&c.LogoPdfFooterRID)
	ds.Meeting_LogoPdfHeaderLID(id).Lazy(&c.LogoPdfHeaderLID)
	ds.Meeting_LogoPdfHeaderRID(id).Lazy(&c.LogoPdfHeaderRID)
	ds.Meeting_LogoProjectorHeaderID(id).Lazy(&c.LogoProjectorHeaderID)
	ds.Meeting_LogoProjectorMainID(id).Lazy(&c.LogoProjectorMainID)
	ds.Meeting_LogoWebHeaderID(id).Lazy(&c.LogoWebHeaderID)
	ds.Meeting_MediafileIDs(id).Lazy(&c.MediafileIDs)
	ds.Meeting_MeetingMediafileIDs(id).Lazy(&c.MeetingMediafileIDs)
	ds.Meeting_MeetingUserIDs(id).Lazy(&c.MeetingUserIDs)
	ds.Meeting_MotionBlockIDs(id).Lazy(&c.MotionBlockIDs)
	ds.Meeting_MotionCategoryIDs(id).Lazy(&c.MotionCategoryIDs)
	ds.Meeting_MotionChangeRecommendationIDs(id).Lazy(&c.MotionChangeRecommendationIDs)
	ds.Meeting_MotionCommentIDs(id).Lazy(&c.MotionCommentIDs)
	ds.Meeting_MotionCommentSectionIDs(id).Lazy(&c.MotionCommentSectionIDs)
	ds.Meeting_MotionEditorIDs(id).Lazy(&c.MotionEditorIDs)
	ds.Meeting_MotionIDs(id).Lazy(&c.MotionIDs)
	ds.Meeting_MotionPollConfigID(id).Lazy(&c.MotionPollConfigID)
	ds.Meeting_MotionStateIDs(id).Lazy(&c.MotionStateIDs)
	ds.Meeting_MotionSubmitterIDs(id).Lazy(&c.MotionSubmitterIDs)
	ds.Meeting_MotionSupporterIDs(id).Lazy(&c.MotionSupporterIDs)
	ds.Meeting_MotionWorkflowIDs(id).Lazy(&c.MotionWorkflowIDs)
	ds.Meeting_MotionWorkingGroupSpeakerIDs(id).Lazy(&c.MotionWorkingGroupSpeakerIDs)
	ds.Meeting_MotionsAmendmentsEnabled(id).Lazy(&c.MotionsAmendmentsEnabled)
	ds.Meeting_MotionsAmendmentsInMainList(id).Lazy(&c.MotionsAmendmentsInMainList)
	ds.Meeting_MotionsAmendmentsMultipleParagraphs(id).Lazy(&c.MotionsAmendmentsMultipleParagraphs)
	ds.Meeting_MotionsAmendmentsOfAmendments(id).Lazy(&c.MotionsAmendmentsOfAmendments)
	ds.Meeting_MotionsAmendmentsPrefix(id).Lazy(&c.MotionsAmendmentsPrefix)
	ds.Meeting_MotionsAmendmentsTextMode(id).Lazy(&c.MotionsAmendmentsTextMode)
	ds.Meeting_MotionsBlockSlideColumns(id).Lazy(&c.MotionsBlockSlideColumns)
	ds.Meeting_MotionsCreateEnableAdditionalSubmitterText(id).Lazy(&c.MotionsCreateEnableAdditionalSubmitterText)
	ds.Meeting_MotionsDefaultAmendmentWorkflowID(id).Lazy(&c.MotionsDefaultAmendmentWorkflowID)
	ds.Meeting_MotionsDefaultLineNumbering(id).Lazy(&c.MotionsDefaultLineNumbering)
	ds.Meeting_MotionsDefaultSorting(id).Lazy(&c.MotionsDefaultSorting)
	ds.Meeting_MotionsDefaultWorkflowID(id).Lazy(&c.MotionsDefaultWorkflowID)
	ds.Meeting_MotionsEnableConsultationSequence(id).Lazy(&c.MotionsEnableConsultationSequence)
	ds.Meeting_MotionsEnableEditor(id).Lazy(&c.MotionsEnableEditor)
	ds.Meeting_MotionsEnableOriginMotionDisplay(id).Lazy(&c.MotionsEnableOriginMotionDisplay)
	ds.Meeting_MotionsEnableReasonOnProjector(id).Lazy(&c.MotionsEnableReasonOnProjector)
	ds.Meeting_MotionsEnableRecommendationOnProjector(id).Lazy(&c.MotionsEnableRecommendationOnProjector)
	ds.Meeting_MotionsEnableRestrictedEditorForManager(id).Lazy(&c.MotionsEnableRestrictedEditorForManager)
	ds.Meeting_MotionsEnableRestrictedEditorForNonManager(id).Lazy(&c.MotionsEnableRestrictedEditorForNonManager)
	ds.Meeting_MotionsEnableSideboxOnProjector(id).Lazy(&c.MotionsEnableSideboxOnProjector)
	ds.Meeting_MotionsEnableTextOnProjector(id).Lazy(&c.MotionsEnableTextOnProjector)
	ds.Meeting_MotionsEnableWorkingGroupSpeaker(id).Lazy(&c.MotionsEnableWorkingGroupSpeaker)
	ds.Meeting_MotionsExportFollowRecommendation(id).Lazy(&c.MotionsExportFollowRecommendation)
	ds.Meeting_MotionsExportPreamble(id).Lazy(&c.MotionsExportPreamble)
	ds.Meeting_MotionsExportSubmitterRecommendation(id).Lazy(&c.MotionsExportSubmitterRecommendation)
	ds.Meeting_MotionsExportTitle(id).Lazy(&c.MotionsExportTitle)
	ds.Meeting_MotionsHideMetadataBackground(id).Lazy(&c.MotionsHideMetadataBackground)
	ds.Meeting_MotionsLineLength(id).Lazy(&c.MotionsLineLength)
	ds.Meeting_MotionsNumberMinDigits(id).Lazy(&c.MotionsNumberMinDigits)
	ds.Meeting_MotionsNumberType(id).Lazy(&c.MotionsNumberType)
	ds.Meeting_MotionsNumberWithBlank(id).Lazy(&c.MotionsNumberWithBlank)
	ds.Meeting_MotionsOriginMotionToggleDefault(id).Lazy(&c.MotionsOriginMotionToggleDefault)
	ds.Meeting_MotionsPreamble(id).Lazy(&c.MotionsPreamble)
	ds.Meeting_MotionsReasonRequired(id).Lazy(&c.MotionsReasonRequired)
	ds.Meeting_MotionsRecommendationTextMode(id).Lazy(&c.MotionsRecommendationTextMode)
	ds.Meeting_MotionsRecommendationsBy(id).Lazy(&c.MotionsRecommendationsBy)
	ds.Meeting_MotionsShowReferringMotions(id).Lazy(&c.MotionsShowReferringMotions)
	ds.Meeting_MotionsShowSequentialNumber(id).Lazy(&c.MotionsShowSequentialNumber)
	ds.Meeting_MotionsSupportersMinAmount(id).Lazy(&c.MotionsSupportersMinAmount)
	ds.Meeting_Name(id).Lazy(&c.Name)
	ds.Meeting_OrganizationTagIDs(id).Lazy(&c.OrganizationTagIDs)
	ds.Meeting_PersonalNoteIDs(id).Lazy(&c.PersonalNoteIDs)
	ds.Meeting_PointOfOrderCategoryIDs(id).Lazy(&c.PointOfOrderCategoryIDs)
	ds.Meeting_PollCountdownID(id).Lazy(&c.PollCountdownID)
	ds.Meeting_PollCoupleCountdown(id).Lazy(&c.PollCoupleCountdown)
	ds.Meeting_PollIDs(id).Lazy(&c.PollIDs)
	ds.Meeting_PollProjectionMaxColumns(id).Lazy(&c.PollProjectionMaxColumns)
	ds.Meeting_PollProjectionNameOrderFirst(id).Lazy(&c.PollProjectionNameOrderFirst)
	ds.Meeting_PollSettingIDs(id).Lazy(&c.PollSettingIDs)
	ds.Meeting_PresentUserIDs(id).Lazy(&c.PresentUserIDs)
	ds.Meeting_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.Meeting_ProjectorCountdownDefaultTime(id).Lazy(&c.ProjectorCountdownDefaultTime)
	ds.Meeting_ProjectorCountdownIDs(id).Lazy(&c.ProjectorCountdownIDs)
	ds.Meeting_ProjectorCountdownWarningTime(id).Lazy(&c.ProjectorCountdownWarningTime)
	ds.Meeting_ProjectorIDs(id).Lazy(&c.ProjectorIDs)
	ds.Meeting_ProjectorMessageIDs(id).Lazy(&c.ProjectorMessageIDs)
	ds.Meeting_ReferenceProjectorID(id).Lazy(&c.ReferenceProjectorID)
	ds.Meeting_RelevantHistoryEntryIDs(id).Lazy(&c.RelevantHistoryEntryIDs)
	ds.Meeting_SpeakerIDs(id).Lazy(&c.SpeakerIDs)
	ds.Meeting_StartTime(id).Lazy(&c.StartTime)
	ds.Meeting_StructureLevelIDs(id).Lazy(&c.StructureLevelIDs)
	ds.Meeting_StructureLevelListOfSpeakersIDs(id).Lazy(&c.StructureLevelListOfSpeakersIDs)
	ds.Meeting_TagIDs(id).Lazy(&c.TagIDs)
	ds.Meeting_TemplateForOrganizationID(id).Lazy(&c.TemplateForOrganizationID)
	ds.Meeting_TimeZone(id).Lazy(&c.TimeZone)
	ds.Meeting_TopicIDs(id).Lazy(&c.TopicIDs)
	ds.Meeting_TopicPollConfigID(id).Lazy(&c.TopicPollConfigID)
	ds.Meeting_UserIDs(id).Lazy(&c.UserIDs)
	ds.Meeting_UsersAllowSelfSetPresent(id).Lazy(&c.UsersAllowSelfSetPresent)
	ds.Meeting_UsersEmailBody(id).Lazy(&c.UsersEmailBody)
	ds.Meeting_UsersEmailReplyto(id).Lazy(&c.UsersEmailReplyto)
	ds.Meeting_UsersEmailSender(id).Lazy(&c.UsersEmailSender)
	ds.Meeting_UsersEmailSubject(id).Lazy(&c.UsersEmailSubject)
	ds.Meeting_UsersEnablePresenceView(id).Lazy(&c.UsersEnablePresenceView)
	ds.Meeting_UsersEnableVoteDelegations(id).Lazy(&c.UsersEnableVoteDelegations)
	ds.Meeting_UsersEnableVoteWeight(id).Lazy(&c.UsersEnableVoteWeight)
	ds.Meeting_UsersForbidDelegatorAsSubmitter(id).Lazy(&c.UsersForbidDelegatorAsSubmitter)
	ds.Meeting_UsersForbidDelegatorAsSupporter(id).Lazy(&c.UsersForbidDelegatorAsSupporter)
	ds.Meeting_UsersForbidDelegatorInListOfSpeakers(id).Lazy(&c.UsersForbidDelegatorInListOfSpeakers)
	ds.Meeting_UsersForbidDelegatorToVote(id).Lazy(&c.UsersForbidDelegatorToVote)
	ds.Meeting_UsersPdfWelcometext(id).Lazy(&c.UsersPdfWelcometext)
	ds.Meeting_UsersPdfWelcometitle(id).Lazy(&c.UsersPdfWelcometitle)
	ds.Meeting_UsersPdfWlanEncryption(id).Lazy(&c.UsersPdfWlanEncryption)
	ds.Meeting_UsersPdfWlanPassword(id).Lazy(&c.UsersPdfWlanPassword)
	ds.Meeting_UsersPdfWlanSsid(id).Lazy(&c.UsersPdfWlanSsid)
	ds.Meeting_UsersVoteDelegationsMaxAmount(id).Lazy(&c.UsersVoteDelegationsMaxAmount)
	ds.Meeting_WelcomeText(id).Lazy(&c.WelcomeText)
	ds.Meeting_WelcomeTitle(id).Lazy(&c.WelcomeTitle)
	return &c
}

func (b *meetingBuilder) Preload(rel builderWrapperI) *meetingBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *meetingBuilder) AdminGroup() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AdminGroupID",
			relField: "AdminGroup",
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *meetingBuilder) AgendaItemList() *agendaItemBuilder {
	return &agendaItemBuilder{
		builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AgendaItemIDs",
			relField: "AgendaItemList",
			many:     true,
			conv:     func(p *AgendaItem) AgendaItem { return *p },
		},
	}
}

func (b *meetingBuilder) AllProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AllProjectionIDs",
			relField: "AllProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *meetingBuilder) AnonymousGroup() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AnonymousGroupID",
			relField: "AnonymousGroup",
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *meetingBuilder) AssignmentCandidateList() *assignmentCandidateBuilder {
	return &assignmentCandidateBuilder{
		builder: builder[assignmentCandidateBuilder, *assignmentCandidateBuilder, AssignmentCandidate, *AssignmentCandidate]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AssignmentCandidateIDs",
			relField: "AssignmentCandidateList",
			many:     true,
			conv:     func(p *AssignmentCandidate) AssignmentCandidate { return *p },
		},
	}
}

func (b *meetingBuilder) AssignmentList() *assignmentBuilder {
	return &assignmentBuilder{
		builder: builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AssignmentIDs",
			relField: "AssignmentList",
			many:     true,
			conv:     func(p *Assignment) Assignment { return *p },
		},
	}
}

func (b *meetingBuilder) AssignmentPollConfig() *meetingPollSettingBuilder {
	return &meetingPollSettingBuilder{
		builder: builder[meetingPollSettingBuilder, *meetingPollSettingBuilder, MeetingPollSetting, *MeetingPollSetting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AssignmentPollConfigID",
			relField: "AssignmentPollConfig",
			conv:     func(p *MeetingPollSetting) MeetingPollSetting { return *p },
		},
	}
}

func (b *meetingBuilder) ChatGroupList() *chatGroupBuilder {
	return &chatGroupBuilder{
		builder: builder[chatGroupBuilder, *chatGroupBuilder, ChatGroup, *ChatGroup]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChatGroupIDs",
			relField: "ChatGroupList",
			many:     true,
			conv:     func(p *ChatGroup) ChatGroup { return *p },
		},
	}
}

func (b *meetingBuilder) ChatMessageList() *chatMessageBuilder {
	return &chatMessageBuilder{
		builder: builder[chatMessageBuilder, *chatMessageBuilder, ChatMessage, *ChatMessage]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChatMessageIDs",
			relField: "ChatMessageList",
			many:     true,
			conv:     func(p *ChatMessage) ChatMessage { return *p },
		},
	}
}

func (b *meetingBuilder) Committee() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CommitteeID",
			relField: "Committee",
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultGroup() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultGroupID",
			relField: "DefaultGroup",
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultMeetingForCommittee() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultMeetingForCommitteeID",
			relField: "DefaultMeetingForCommittee",
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorAgendaItemListList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorAgendaItemListIDs",
			relField: "DefaultProjectorAgendaItemListList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorAmendmentList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorAmendmentIDs",
			relField: "DefaultProjectorAmendmentList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorAssignmentList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorAssignmentIDs",
			relField: "DefaultProjectorAssignmentList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorAssignmentPollList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorAssignmentPollIDs",
			relField: "DefaultProjectorAssignmentPollList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorCountdownList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorCountdownIDs",
			relField: "DefaultProjectorCountdownList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorCurrentLosList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorCurrentLosIDs",
			relField: "DefaultProjectorCurrentLosList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorListOfSpeakersList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorListOfSpeakersIDs",
			relField: "DefaultProjectorListOfSpeakersList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorMediafileList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorMediafileIDs",
			relField: "DefaultProjectorMediafileList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorMessageList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorMessageIDs",
			relField: "DefaultProjectorMessageList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorMotionBlockList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorMotionBlockIDs",
			relField: "DefaultProjectorMotionBlockList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorMotionList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorMotionIDs",
			relField: "DefaultProjectorMotionList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorMotionPollList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorMotionPollIDs",
			relField: "DefaultProjectorMotionPollList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorTopicList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorTopicIDs",
			relField: "DefaultProjectorTopicList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) DefaultProjectorTopicPollList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultProjectorTopicPollIDs",
			relField: "DefaultProjectorTopicPollList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) FontBold() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FontBoldID",
			relField: "FontBold",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) FontBoldItalic() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FontBoldItalicID",
			relField: "FontBoldItalic",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) FontChyronSpeakerName() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FontChyronSpeakerNameID",
			relField: "FontChyronSpeakerName",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) FontItalic() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FontItalicID",
			relField: "FontItalic",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) FontMonospace() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FontMonospaceID",
			relField: "FontMonospace",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) FontProjectorH1() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FontProjectorH1ID",
			relField: "FontProjectorH1",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) FontProjectorH2() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FontProjectorH2ID",
			relField: "FontProjectorH2",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) FontRegular() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FontRegularID",
			relField: "FontRegular",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) ForwardedMotionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ForwardedMotionIDs",
			relField: "ForwardedMotionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *meetingBuilder) GroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "GroupIDs",
			relField: "GroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *meetingBuilder) IsActiveInOrganization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "IsActiveInOrganizationID",
			relField: "IsActiveInOrganization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (b *meetingBuilder) IsArchivedInOrganization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "IsArchivedInOrganizationID",
			relField: "IsArchivedInOrganization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (b *meetingBuilder) ListOfSpeakersCountdown() *projectorCountdownBuilder {
	return &projectorCountdownBuilder{
		builder: builder[projectorCountdownBuilder, *projectorCountdownBuilder, ProjectorCountdown, *ProjectorCountdown]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersCountdownID",
			relField: "ListOfSpeakersCountdown",
			conv:     func(p *ProjectorCountdown) ProjectorCountdown { return *p },
		},
	}
}

func (b *meetingBuilder) ListOfSpeakersList() *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersIDs",
			relField: "ListOfSpeakersList",
			many:     true,
			conv:     func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

func (b *meetingBuilder) LogoPdfBallotPaper() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LogoPdfBallotPaperID",
			relField: "LogoPdfBallotPaper",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) LogoPdfFooterL() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LogoPdfFooterLID",
			relField: "LogoPdfFooterL",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) LogoPdfFooterR() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LogoPdfFooterRID",
			relField: "LogoPdfFooterR",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) LogoPdfHeaderL() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LogoPdfHeaderLID",
			relField: "LogoPdfHeaderL",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) LogoPdfHeaderR() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LogoPdfHeaderRID",
			relField: "LogoPdfHeaderR",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) LogoProjectorHeader() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LogoProjectorHeaderID",
			relField: "LogoProjectorHeader",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) LogoProjectorMain() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LogoProjectorMainID",
			relField: "LogoProjectorMain",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) LogoWebHeader() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LogoWebHeaderID",
			relField: "LogoWebHeader",
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) MediafileList() *mediafileBuilder {
	return &mediafileBuilder{
		builder: builder[mediafileBuilder, *mediafileBuilder, Mediafile, *Mediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MediafileIDs",
			relField: "MediafileList",
			many:     true,
			conv:     func(p *Mediafile) Mediafile { return *p },
		},
	}
}

func (b *meetingBuilder) MeetingMediafileList() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingMediafileIDs",
			relField: "MeetingMediafileList",
			many:     true,
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *meetingBuilder) MeetingUserList() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserIDs",
			relField: "MeetingUserList",
			many:     true,
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *meetingBuilder) MotionBlockList() *motionBlockBuilder {
	return &motionBlockBuilder{
		builder: builder[motionBlockBuilder, *motionBlockBuilder, MotionBlock, *MotionBlock]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionBlockIDs",
			relField: "MotionBlockList",
			many:     true,
			conv:     func(p *MotionBlock) MotionBlock { return *p },
		},
	}
}

func (b *meetingBuilder) MotionCategoryList() *motionCategoryBuilder {
	return &motionCategoryBuilder{
		builder: builder[motionCategoryBuilder, *motionCategoryBuilder, MotionCategory, *MotionCategory]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionCategoryIDs",
			relField: "MotionCategoryList",
			many:     true,
			conv:     func(p *MotionCategory) MotionCategory { return *p },
		},
	}
}

func (b *meetingBuilder) MotionChangeRecommendationList() *motionChangeRecommendationBuilder {
	return &motionChangeRecommendationBuilder{
		builder: builder[motionChangeRecommendationBuilder, *motionChangeRecommendationBuilder, MotionChangeRecommendation, *MotionChangeRecommendation]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionChangeRecommendationIDs",
			relField: "MotionChangeRecommendationList",
			many:     true,
			conv:     func(p *MotionChangeRecommendation) MotionChangeRecommendation { return *p },
		},
	}
}

func (b *meetingBuilder) MotionCommentList() *motionCommentBuilder {
	return &motionCommentBuilder{
		builder: builder[motionCommentBuilder, *motionCommentBuilder, MotionComment, *MotionComment]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionCommentIDs",
			relField: "MotionCommentList",
			many:     true,
			conv:     func(p *MotionComment) MotionComment { return *p },
		},
	}
}

func (b *meetingBuilder) MotionCommentSectionList() *motionCommentSectionBuilder {
	return &motionCommentSectionBuilder{
		builder: builder[motionCommentSectionBuilder, *motionCommentSectionBuilder, MotionCommentSection, *MotionCommentSection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionCommentSectionIDs",
			relField: "MotionCommentSectionList",
			many:     true,
			conv:     func(p *MotionCommentSection) MotionCommentSection { return *p },
		},
	}
}

func (b *meetingBuilder) MotionEditorList() *motionEditorBuilder {
	return &motionEditorBuilder{
		builder: builder[motionEditorBuilder, *motionEditorBuilder, MotionEditor, *MotionEditor]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionEditorIDs",
			relField: "MotionEditorList",
			many:     true,
			conv:     func(p *MotionEditor) MotionEditor { return *p },
		},
	}
}

func (b *meetingBuilder) MotionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionIDs",
			relField: "MotionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *meetingBuilder) MotionPollConfig() *meetingPollSettingBuilder {
	return &meetingPollSettingBuilder{
		builder: builder[meetingPollSettingBuilder, *meetingPollSettingBuilder, MeetingPollSetting, *MeetingPollSetting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionPollConfigID",
			relField: "MotionPollConfig",
			conv:     func(p *MeetingPollSetting) MeetingPollSetting { return *p },
		},
	}
}

func (b *meetingBuilder) MotionStateList() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionStateIDs",
			relField: "MotionStateList",
			many:     true,
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (b *meetingBuilder) MotionSubmitterList() *motionSubmitterBuilder {
	return &motionSubmitterBuilder{
		builder: builder[motionSubmitterBuilder, *motionSubmitterBuilder, MotionSubmitter, *MotionSubmitter]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionSubmitterIDs",
			relField: "MotionSubmitterList",
			many:     true,
			conv:     func(p *MotionSubmitter) MotionSubmitter { return *p },
		},
	}
}

func (b *meetingBuilder) MotionSupporterList() *motionSupporterBuilder {
	return &motionSupporterBuilder{
		builder: builder[motionSupporterBuilder, *motionSupporterBuilder, MotionSupporter, *MotionSupporter]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionSupporterIDs",
			relField: "MotionSupporterList",
			many:     true,
			conv:     func(p *MotionSupporter) MotionSupporter { return *p },
		},
	}
}

func (b *meetingBuilder) MotionWorkflowList() *motionWorkflowBuilder {
	return &motionWorkflowBuilder{
		builder: builder[motionWorkflowBuilder, *motionWorkflowBuilder, MotionWorkflow, *MotionWorkflow]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionWorkflowIDs",
			relField: "MotionWorkflowList",
			many:     true,
			conv:     func(p *MotionWorkflow) MotionWorkflow { return *p },
		},
	}
}

func (b *meetingBuilder) MotionWorkingGroupSpeakerList() *motionWorkingGroupSpeakerBuilder {
	return &motionWorkingGroupSpeakerBuilder{
		builder: builder[motionWorkingGroupSpeakerBuilder, *motionWorkingGroupSpeakerBuilder, MotionWorkingGroupSpeaker, *MotionWorkingGroupSpeaker]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionWorkingGroupSpeakerIDs",
			relField: "MotionWorkingGroupSpeakerList",
			many:     true,
			conv:     func(p *MotionWorkingGroupSpeaker) MotionWorkingGroupSpeaker { return *p },
		},
	}
}

func (b *meetingBuilder) MotionsDefaultAmendmentWorkflow() *motionWorkflowBuilder {
	return &motionWorkflowBuilder{
		builder: builder[motionWorkflowBuilder, *motionWorkflowBuilder, MotionWorkflow, *MotionWorkflow]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionsDefaultAmendmentWorkflowID",
			relField: "MotionsDefaultAmendmentWorkflow",
			conv:     func(p *MotionWorkflow) MotionWorkflow { return *p },
		},
	}
}

func (b *meetingBuilder) MotionsDefaultWorkflow() *motionWorkflowBuilder {
	return &motionWorkflowBuilder{
		builder: builder[motionWorkflowBuilder, *motionWorkflowBuilder, MotionWorkflow, *MotionWorkflow]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionsDefaultWorkflowID",
			relField: "MotionsDefaultWorkflow",
			conv:     func(p *MotionWorkflow) MotionWorkflow { return *p },
		},
	}
}

func (b *meetingBuilder) OrganizationTagList() *organizationTagBuilder {
	return &organizationTagBuilder{
		builder: builder[organizationTagBuilder, *organizationTagBuilder, OrganizationTag, *OrganizationTag]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationTagIDs",
			relField: "OrganizationTagList",
			many:     true,
			conv:     func(p *OrganizationTag) OrganizationTag { return *p },
		},
	}
}

func (b *meetingBuilder) PersonalNoteList() *personalNoteBuilder {
	return &personalNoteBuilder{
		builder: builder[personalNoteBuilder, *personalNoteBuilder, PersonalNote, *PersonalNote]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PersonalNoteIDs",
			relField: "PersonalNoteList",
			many:     true,
			conv:     func(p *PersonalNote) PersonalNote { return *p },
		},
	}
}

func (b *meetingBuilder) PointOfOrderCategoryList() *pointOfOrderCategoryBuilder {
	return &pointOfOrderCategoryBuilder{
		builder: builder[pointOfOrderCategoryBuilder, *pointOfOrderCategoryBuilder, PointOfOrderCategory, *PointOfOrderCategory]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PointOfOrderCategoryIDs",
			relField: "PointOfOrderCategoryList",
			many:     true,
			conv:     func(p *PointOfOrderCategory) PointOfOrderCategory { return *p },
		},
	}
}

func (b *meetingBuilder) PollCountdown() *projectorCountdownBuilder {
	return &projectorCountdownBuilder{
		builder: builder[projectorCountdownBuilder, *projectorCountdownBuilder, ProjectorCountdown, *ProjectorCountdown]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollCountdownID",
			relField: "PollCountdown",
			conv:     func(p *ProjectorCountdown) ProjectorCountdown { return *p },
		},
	}
}

func (b *meetingBuilder) PollList() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollIDs",
			relField: "PollList",
			many:     true,
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (b *meetingBuilder) PollSettingList() *meetingPollSettingBuilder {
	return &meetingPollSettingBuilder{
		builder: builder[meetingPollSettingBuilder, *meetingPollSettingBuilder, MeetingPollSetting, *MeetingPollSetting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollSettingIDs",
			relField: "PollSettingList",
			many:     true,
			conv:     func(p *MeetingPollSetting) MeetingPollSetting { return *p },
		},
	}
}

func (b *meetingBuilder) PresentUserList() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PresentUserIDs",
			relField: "PresentUserList",
			many:     true,
			conv:     func(p *User) User { return *p },
		},
	}
}

func (b *meetingBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *meetingBuilder) ProjectorCountdownList() *projectorCountdownBuilder {
	return &projectorCountdownBuilder{
		builder: builder[projectorCountdownBuilder, *projectorCountdownBuilder, ProjectorCountdown, *ProjectorCountdown]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectorCountdownIDs",
			relField: "ProjectorCountdownList",
			many:     true,
			conv:     func(p *ProjectorCountdown) ProjectorCountdown { return *p },
		},
	}
}

func (b *meetingBuilder) ProjectorList() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectorIDs",
			relField: "ProjectorList",
			many:     true,
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) ProjectorMessageList() *projectorMessageBuilder {
	return &projectorMessageBuilder{
		builder: builder[projectorMessageBuilder, *projectorMessageBuilder, ProjectorMessage, *ProjectorMessage]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectorMessageIDs",
			relField: "ProjectorMessageList",
			many:     true,
			conv:     func(p *ProjectorMessage) ProjectorMessage { return *p },
		},
	}
}

func (b *meetingBuilder) ReferenceProjector() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ReferenceProjectorID",
			relField: "ReferenceProjector",
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *meetingBuilder) RelevantHistoryEntryList() *historyEntryBuilder {
	return &historyEntryBuilder{
		builder: builder[historyEntryBuilder, *historyEntryBuilder, HistoryEntry, *HistoryEntry]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "RelevantHistoryEntryIDs",
			relField: "RelevantHistoryEntryList",
			many:     true,
			conv:     func(p *HistoryEntry) HistoryEntry { return *p },
		},
	}
}

func (b *meetingBuilder) SpeakerList() *speakerBuilder {
	return &speakerBuilder{
		builder: builder[speakerBuilder, *speakerBuilder, Speaker, *Speaker]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SpeakerIDs",
			relField: "SpeakerList",
			many:     true,
			conv:     func(p *Speaker) Speaker { return *p },
		},
	}
}

func (b *meetingBuilder) StructureLevelList() *structureLevelBuilder {
	return &structureLevelBuilder{
		builder: builder[structureLevelBuilder, *structureLevelBuilder, StructureLevel, *StructureLevel]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StructureLevelIDs",
			relField: "StructureLevelList",
			many:     true,
			conv:     func(p *StructureLevel) StructureLevel { return *p },
		},
	}
}

func (b *meetingBuilder) StructureLevelListOfSpeakersList() *structureLevelListOfSpeakersBuilder {
	return &structureLevelListOfSpeakersBuilder{
		builder: builder[structureLevelListOfSpeakersBuilder, *structureLevelListOfSpeakersBuilder, StructureLevelListOfSpeakers, *StructureLevelListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StructureLevelListOfSpeakersIDs",
			relField: "StructureLevelListOfSpeakersList",
			many:     true,
			conv:     func(p *StructureLevelListOfSpeakers) StructureLevelListOfSpeakers { return *p },
		},
	}
}

func (b *meetingBuilder) TagList() *tagBuilder {
	return &tagBuilder{
		builder: builder[tagBuilder, *tagBuilder, Tag, *Tag]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "TagIDs",
			relField: "TagList",
			many:     true,
			conv:     func(p *Tag) Tag { return *p },
		},
	}
}

func (b *meetingBuilder) TemplateForOrganization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "TemplateForOrganizationID",
			relField: "TemplateForOrganization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (b *meetingBuilder) TopicList() *topicBuilder {
	return &topicBuilder{
		builder: builder[topicBuilder, *topicBuilder, Topic, *Topic]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "TopicIDs",
			relField: "TopicList",
			many:     true,
			conv:     func(p *Topic) Topic { return *p },
		},
	}
}

func (b *meetingBuilder) TopicPollConfig() *meetingPollSettingBuilder {
	return &meetingPollSettingBuilder{
		builder: builder[meetingPollSettingBuilder, *meetingPollSettingBuilder, MeetingPollSetting, *MeetingPollSetting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "TopicPollConfigID",
			relField: "TopicPollConfig",
			conv:     func(p *MeetingPollSetting) MeetingPollSetting { return *p },
		},
	}
}

func (b *meetingBuilder) UserList() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UserIDs",
			relField: "UserList",
			many:     true,
			conv:     func(p *User) User { return *p },
		},
	}
}

func (r *Fetch) Meeting(ids ...int) *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Meeting) Meeting { return *p },
		},
	}
}

// MeetingMediafile has all fields from meeting_mediafile.
type MeetingMediafile struct {
	AccessGroupIDs                         []int
	AttachmentIDs                          []string
	ID                                     int
	InheritedAccessGroupIDs                []int
	IsPublic                               bool
	ListOfSpeakersID                       dsfetch.Maybe[int]
	MediafileID                            int
	MeetingID                              int
	ProjectionIDs                          []int
	UsedAsFontBoldInMeetingID              dsfetch.Maybe[int]
	UsedAsFontBoldItalicInMeetingID        dsfetch.Maybe[int]
	UsedAsFontChyronSpeakerNameInMeetingID dsfetch.Maybe[int]
	UsedAsFontItalicInMeetingID            dsfetch.Maybe[int]
	UsedAsFontMonospaceInMeetingID         dsfetch.Maybe[int]
	UsedAsFontProjectorH1InMeetingID       dsfetch.Maybe[int]
	UsedAsFontProjectorH2InMeetingID       dsfetch.Maybe[int]
	UsedAsFontRegularInMeetingID           dsfetch.Maybe[int]
	UsedAsLogoPdfBallotPaperInMeetingID    dsfetch.Maybe[int]
	UsedAsLogoPdfFooterLInMeetingID        dsfetch.Maybe[int]
	UsedAsLogoPdfFooterRInMeetingID        dsfetch.Maybe[int]
	UsedAsLogoPdfHeaderLInMeetingID        dsfetch.Maybe[int]
	UsedAsLogoPdfHeaderRInMeetingID        dsfetch.Maybe[int]
	UsedAsLogoProjectorHeaderInMeetingID   dsfetch.Maybe[int]
	UsedAsLogoProjectorMainInMeetingID     dsfetch.Maybe[int]
	UsedAsLogoWebHeaderInMeetingID         dsfetch.Maybe[int]
	AccessGroupList                        []Group
	InheritedAccessGroupList               []Group
	ListOfSpeakers                         *dsfetch.Maybe[ListOfSpeakers]
	Mediafile                              *Mediafile
	Meeting                                *Meeting
	ProjectionList                         []Projection
	UsedAsFontBoldInMeeting                *dsfetch.Maybe[Meeting]
	UsedAsFontBoldItalicInMeeting          *dsfetch.Maybe[Meeting]
	UsedAsFontChyronSpeakerNameInMeeting   *dsfetch.Maybe[Meeting]
	UsedAsFontItalicInMeeting              *dsfetch.Maybe[Meeting]
	UsedAsFontMonospaceInMeeting           *dsfetch.Maybe[Meeting]
	UsedAsFontProjectorH1InMeeting         *dsfetch.Maybe[Meeting]
	UsedAsFontProjectorH2InMeeting         *dsfetch.Maybe[Meeting]
	UsedAsFontRegularInMeeting             *dsfetch.Maybe[Meeting]
	UsedAsLogoPdfBallotPaperInMeeting      *dsfetch.Maybe[Meeting]
	UsedAsLogoPdfFooterLInMeeting          *dsfetch.Maybe[Meeting]
	UsedAsLogoPdfFooterRInMeeting          *dsfetch.Maybe[Meeting]
	UsedAsLogoPdfHeaderLInMeeting          *dsfetch.Maybe[Meeting]
	UsedAsLogoPdfHeaderRInMeeting          *dsfetch.Maybe[Meeting]
	UsedAsLogoProjectorHeaderInMeeting     *dsfetch.Maybe[Meeting]
	UsedAsLogoProjectorMainInMeeting       *dsfetch.Maybe[Meeting]
	UsedAsLogoWebHeaderInMeeting           *dsfetch.Maybe[Meeting]
}

type meetingMediafileBuilder struct {
	builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]
}

func (b *meetingMediafileBuilder) lazy(ds *Fetch, idI any) *MeetingMediafile {
	id := idI.(int)
	c := MeetingMediafile{}
	ds.MeetingMediafile_AccessGroupIDs(id).Lazy(&c.AccessGroupIDs)
	ds.MeetingMediafile_AttachmentIDs(id).Lazy(&c.AttachmentIDs)
	ds.MeetingMediafile_ID(id).Lazy(&c.ID)
	ds.MeetingMediafile_InheritedAccessGroupIDs(id).Lazy(&c.InheritedAccessGroupIDs)
	ds.MeetingMediafile_IsPublic(id).Lazy(&c.IsPublic)
	ds.MeetingMediafile_ListOfSpeakersID(id).Lazy(&c.ListOfSpeakersID)
	ds.MeetingMediafile_MediafileID(id).Lazy(&c.MediafileID)
	ds.MeetingMediafile_MeetingID(id).Lazy(&c.MeetingID)
	ds.MeetingMediafile_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.MeetingMediafile_UsedAsFontBoldInMeetingID(id).Lazy(&c.UsedAsFontBoldInMeetingID)
	ds.MeetingMediafile_UsedAsFontBoldItalicInMeetingID(id).Lazy(&c.UsedAsFontBoldItalicInMeetingID)
	ds.MeetingMediafile_UsedAsFontChyronSpeakerNameInMeetingID(id).Lazy(&c.UsedAsFontChyronSpeakerNameInMeetingID)
	ds.MeetingMediafile_UsedAsFontItalicInMeetingID(id).Lazy(&c.UsedAsFontItalicInMeetingID)
	ds.MeetingMediafile_UsedAsFontMonospaceInMeetingID(id).Lazy(&c.UsedAsFontMonospaceInMeetingID)
	ds.MeetingMediafile_UsedAsFontProjectorH1InMeetingID(id).Lazy(&c.UsedAsFontProjectorH1InMeetingID)
	ds.MeetingMediafile_UsedAsFontProjectorH2InMeetingID(id).Lazy(&c.UsedAsFontProjectorH2InMeetingID)
	ds.MeetingMediafile_UsedAsFontRegularInMeetingID(id).Lazy(&c.UsedAsFontRegularInMeetingID)
	ds.MeetingMediafile_UsedAsLogoPdfBallotPaperInMeetingID(id).Lazy(&c.UsedAsLogoPdfBallotPaperInMeetingID)
	ds.MeetingMediafile_UsedAsLogoPdfFooterLInMeetingID(id).Lazy(&c.UsedAsLogoPdfFooterLInMeetingID)
	ds.MeetingMediafile_UsedAsLogoPdfFooterRInMeetingID(id).Lazy(&c.UsedAsLogoPdfFooterRInMeetingID)
	ds.MeetingMediafile_UsedAsLogoPdfHeaderLInMeetingID(id).Lazy(&c.UsedAsLogoPdfHeaderLInMeetingID)
	ds.MeetingMediafile_UsedAsLogoPdfHeaderRInMeetingID(id).Lazy(&c.UsedAsLogoPdfHeaderRInMeetingID)
	ds.MeetingMediafile_UsedAsLogoProjectorHeaderInMeetingID(id).Lazy(&c.UsedAsLogoProjectorHeaderInMeetingID)
	ds.MeetingMediafile_UsedAsLogoProjectorMainInMeetingID(id).Lazy(&c.UsedAsLogoProjectorMainInMeetingID)
	ds.MeetingMediafile_UsedAsLogoWebHeaderInMeetingID(id).Lazy(&c.UsedAsLogoWebHeaderInMeetingID)
	return &c
}

func (b *meetingMediafileBuilder) Preload(rel builderWrapperI) *meetingMediafileBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *meetingMediafileBuilder) AccessGroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AccessGroupIDs",
			relField: "AccessGroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) InheritedAccessGroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "InheritedAccessGroupIDs",
			relField: "InheritedAccessGroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) ListOfSpeakers() *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersID",
			relField: "ListOfSpeakers",
			conv:     func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) Mediafile() *mediafileBuilder {
	return &mediafileBuilder{
		builder: builder[mediafileBuilder, *mediafileBuilder, Mediafile, *Mediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MediafileID",
			relField: "Mediafile",
			conv:     func(p *Mediafile) Mediafile { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsFontBoldInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsFontBoldInMeetingID",
			relField: "UsedAsFontBoldInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsFontBoldItalicInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsFontBoldItalicInMeetingID",
			relField: "UsedAsFontBoldItalicInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsFontChyronSpeakerNameInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsFontChyronSpeakerNameInMeetingID",
			relField: "UsedAsFontChyronSpeakerNameInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsFontItalicInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsFontItalicInMeetingID",
			relField: "UsedAsFontItalicInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsFontMonospaceInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsFontMonospaceInMeetingID",
			relField: "UsedAsFontMonospaceInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsFontProjectorH1InMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsFontProjectorH1InMeetingID",
			relField: "UsedAsFontProjectorH1InMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsFontProjectorH2InMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsFontProjectorH2InMeetingID",
			relField: "UsedAsFontProjectorH2InMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsFontRegularInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsFontRegularInMeetingID",
			relField: "UsedAsFontRegularInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsLogoPdfBallotPaperInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsLogoPdfBallotPaperInMeetingID",
			relField: "UsedAsLogoPdfBallotPaperInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsLogoPdfFooterLInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsLogoPdfFooterLInMeetingID",
			relField: "UsedAsLogoPdfFooterLInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsLogoPdfFooterRInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsLogoPdfFooterRInMeetingID",
			relField: "UsedAsLogoPdfFooterRInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsLogoPdfHeaderLInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsLogoPdfHeaderLInMeetingID",
			relField: "UsedAsLogoPdfHeaderLInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsLogoPdfHeaderRInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsLogoPdfHeaderRInMeetingID",
			relField: "UsedAsLogoPdfHeaderRInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsLogoProjectorHeaderInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsLogoProjectorHeaderInMeetingID",
			relField: "UsedAsLogoProjectorHeaderInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsLogoProjectorMainInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsLogoProjectorMainInMeetingID",
			relField: "UsedAsLogoProjectorMainInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingMediafileBuilder) UsedAsLogoWebHeaderInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsLogoWebHeaderInMeetingID",
			relField: "UsedAsLogoWebHeaderInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (r *Fetch) MeetingMediafile(ids ...int) *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

// MeetingPollSetting has all fields from meeting_poll_setting.
type MeetingPollSetting struct {
	AllowLiveVoting                       bool
	EnableCumulativeVoting                bool
	EnableLiveVoting                      bool
	EnableMajorities                      bool
	EnableMaxOptionsLimit                 bool
	EnableMaxYesVotes                     bool
	GroupIDs                              []int
	ID                                    int
	MeetingID                             int
	Method                                dstypes.MeetingPollSetting_Method
	OnehundredPercentBase                 string
	RequiredMajority                      string
	SortResultByVotes                     bool
	UsedAsAssignmentPollConfigInMeetingID dsfetch.Maybe[int]
	UsedAsMotionPollConfigInMeetingID     dsfetch.Maybe[int]
	UsedAsTopicPollConfigInMeetingID      dsfetch.Maybe[int]
	Visibility                            dstypes.PollVisibility
	GroupList                             []Group
	Meeting                               *Meeting
	UsedAsAssignmentPollConfigInMeeting   *dsfetch.Maybe[Meeting]
	UsedAsMotionPollConfigInMeeting       *dsfetch.Maybe[Meeting]
	UsedAsTopicPollConfigInMeeting        *dsfetch.Maybe[Meeting]
}

type meetingPollSettingBuilder struct {
	builder[meetingPollSettingBuilder, *meetingPollSettingBuilder, MeetingPollSetting, *MeetingPollSetting]
}

func (b *meetingPollSettingBuilder) lazy(ds *Fetch, idI any) *MeetingPollSetting {
	id := idI.(int)
	c := MeetingPollSetting{}
	ds.MeetingPollSetting_AllowLiveVoting(id).Lazy(&c.AllowLiveVoting)
	ds.MeetingPollSetting_EnableCumulativeVoting(id).Lazy(&c.EnableCumulativeVoting)
	ds.MeetingPollSetting_EnableLiveVoting(id).Lazy(&c.EnableLiveVoting)
	ds.MeetingPollSetting_EnableMajorities(id).Lazy(&c.EnableMajorities)
	ds.MeetingPollSetting_EnableMaxOptionsLimit(id).Lazy(&c.EnableMaxOptionsLimit)
	ds.MeetingPollSetting_EnableMaxYesVotes(id).Lazy(&c.EnableMaxYesVotes)
	ds.MeetingPollSetting_GroupIDs(id).Lazy(&c.GroupIDs)
	ds.MeetingPollSetting_ID(id).Lazy(&c.ID)
	ds.MeetingPollSetting_MeetingID(id).Lazy(&c.MeetingID)
	ds.MeetingPollSetting_Method(id).Lazy(&c.Method)
	ds.MeetingPollSetting_OnehundredPercentBase(id).Lazy(&c.OnehundredPercentBase)
	ds.MeetingPollSetting_RequiredMajority(id).Lazy(&c.RequiredMajority)
	ds.MeetingPollSetting_SortResultByVotes(id).Lazy(&c.SortResultByVotes)
	ds.MeetingPollSetting_UsedAsAssignmentPollConfigInMeetingID(id).Lazy(&c.UsedAsAssignmentPollConfigInMeetingID)
	ds.MeetingPollSetting_UsedAsMotionPollConfigInMeetingID(id).Lazy(&c.UsedAsMotionPollConfigInMeetingID)
	ds.MeetingPollSetting_UsedAsTopicPollConfigInMeetingID(id).Lazy(&c.UsedAsTopicPollConfigInMeetingID)
	ds.MeetingPollSetting_Visibility(id).Lazy(&c.Visibility)
	return &c
}

func (b *meetingPollSettingBuilder) Preload(rel builderWrapperI) *meetingPollSettingBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *meetingPollSettingBuilder) GroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "GroupIDs",
			relField: "GroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *meetingPollSettingBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingPollSettingBuilder) UsedAsAssignmentPollConfigInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsAssignmentPollConfigInMeetingID",
			relField: "UsedAsAssignmentPollConfigInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingPollSettingBuilder) UsedAsMotionPollConfigInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsMotionPollConfigInMeetingID",
			relField: "UsedAsMotionPollConfigInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingPollSettingBuilder) UsedAsTopicPollConfigInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsTopicPollConfigInMeetingID",
			relField: "UsedAsTopicPollConfigInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (r *Fetch) MeetingPollSetting(ids ...int) *meetingPollSettingBuilder {
	return &meetingPollSettingBuilder{
		builder: builder[meetingPollSettingBuilder, *meetingPollSettingBuilder, MeetingPollSetting, *MeetingPollSetting]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MeetingPollSetting) MeetingPollSetting { return *p },
		},
	}
}

// MeetingUser has all fields from meeting_user.
type MeetingUser struct {
	AboutMe                       string
	ActingBallotIDs               []int
	AssignmentCandidateIDs        []int
	ChatMessageIDs                []int
	Comment                       string
	GroupIDs                      []int
	ID                            int
	LockedOut                     bool
	MeetingID                     int
	MotionEditorIDs               []int
	MotionSubmitterIDs            []int
	MotionSupporterIDs            []int
	MotionWorkingGroupSpeakerIDs  []int
	Number                        string
	PersonalNoteIDs               []int
	PollDelegatedEntitledUserIDs  []int
	PollEntitledUserIDs           []int
	PollOptionIDs                 []int
	RepresentedBallotIDs          []int
	SpeakerIDs                    []int
	StructureLevelIDs             []int
	UserID                        int
	VoteDelegatedToIDs            []int
	VoteDelegationsFromIDs        []int
	VoteWeight                    decimal.Decimal
	ActingBallotList              []PollBallotUser
	AssignmentCandidateList       []AssignmentCandidate
	ChatMessageList               []ChatMessage
	GroupList                     []Group
	Meeting                       *Meeting
	MotionEditorList              []MotionEditor
	MotionSubmitterList           []MotionSubmitter
	MotionSupporterList           []MotionSupporter
	MotionWorkingGroupSpeakerList []MotionWorkingGroupSpeaker
	PersonalNoteList              []PersonalNote
	PollDelegatedEntitledUserList []PollEntitledUser
	PollEntitledUserList          []PollEntitledUser
	PollOptionList                []PollOption
	RepresentedBallotList         []PollBallotUser
	SpeakerList                   []Speaker
	StructureLevelList            []StructureLevel
	User                          *User
	VoteDelegatedToList           []MeetingUser
	VoteDelegationsFromList       []MeetingUser
}

type meetingUserBuilder struct {
	builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]
}

func (b *meetingUserBuilder) lazy(ds *Fetch, idI any) *MeetingUser {
	id := idI.(int)
	c := MeetingUser{}
	ds.MeetingUser_AboutMe(id).Lazy(&c.AboutMe)
	ds.MeetingUser_ActingBallotIDs(id).Lazy(&c.ActingBallotIDs)
	ds.MeetingUser_AssignmentCandidateIDs(id).Lazy(&c.AssignmentCandidateIDs)
	ds.MeetingUser_ChatMessageIDs(id).Lazy(&c.ChatMessageIDs)
	ds.MeetingUser_Comment(id).Lazy(&c.Comment)
	ds.MeetingUser_GroupIDs(id).Lazy(&c.GroupIDs)
	ds.MeetingUser_ID(id).Lazy(&c.ID)
	ds.MeetingUser_LockedOut(id).Lazy(&c.LockedOut)
	ds.MeetingUser_MeetingID(id).Lazy(&c.MeetingID)
	ds.MeetingUser_MotionEditorIDs(id).Lazy(&c.MotionEditorIDs)
	ds.MeetingUser_MotionSubmitterIDs(id).Lazy(&c.MotionSubmitterIDs)
	ds.MeetingUser_MotionSupporterIDs(id).Lazy(&c.MotionSupporterIDs)
	ds.MeetingUser_MotionWorkingGroupSpeakerIDs(id).Lazy(&c.MotionWorkingGroupSpeakerIDs)
	ds.MeetingUser_Number(id).Lazy(&c.Number)
	ds.MeetingUser_PersonalNoteIDs(id).Lazy(&c.PersonalNoteIDs)
	ds.MeetingUser_PollDelegatedEntitledUserIDs(id).Lazy(&c.PollDelegatedEntitledUserIDs)
	ds.MeetingUser_PollEntitledUserIDs(id).Lazy(&c.PollEntitledUserIDs)
	ds.MeetingUser_PollOptionIDs(id).Lazy(&c.PollOptionIDs)
	ds.MeetingUser_RepresentedBallotIDs(id).Lazy(&c.RepresentedBallotIDs)
	ds.MeetingUser_SpeakerIDs(id).Lazy(&c.SpeakerIDs)
	ds.MeetingUser_StructureLevelIDs(id).Lazy(&c.StructureLevelIDs)
	ds.MeetingUser_UserID(id).Lazy(&c.UserID)
	ds.MeetingUser_VoteDelegatedToIDs(id).Lazy(&c.VoteDelegatedToIDs)
	ds.MeetingUser_VoteDelegationsFromIDs(id).Lazy(&c.VoteDelegationsFromIDs)
	ds.MeetingUser_VoteWeight(id).Lazy(&c.VoteWeight)
	return &c
}

func (b *meetingUserBuilder) Preload(rel builderWrapperI) *meetingUserBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *meetingUserBuilder) ActingBallotList() *pollBallotUserBuilder {
	return &pollBallotUserBuilder{
		builder: builder[pollBallotUserBuilder, *pollBallotUserBuilder, PollBallotUser, *PollBallotUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ActingBallotIDs",
			relField: "ActingBallotList",
			many:     true,
			conv:     func(p *PollBallotUser) PollBallotUser { return *p },
		},
	}
}

func (b *meetingUserBuilder) AssignmentCandidateList() *assignmentCandidateBuilder {
	return &assignmentCandidateBuilder{
		builder: builder[assignmentCandidateBuilder, *assignmentCandidateBuilder, AssignmentCandidate, *AssignmentCandidate]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AssignmentCandidateIDs",
			relField: "AssignmentCandidateList",
			many:     true,
			conv:     func(p *AssignmentCandidate) AssignmentCandidate { return *p },
		},
	}
}

func (b *meetingUserBuilder) ChatMessageList() *chatMessageBuilder {
	return &chatMessageBuilder{
		builder: builder[chatMessageBuilder, *chatMessageBuilder, ChatMessage, *ChatMessage]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChatMessageIDs",
			relField: "ChatMessageList",
			many:     true,
			conv:     func(p *ChatMessage) ChatMessage { return *p },
		},
	}
}

func (b *meetingUserBuilder) GroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "GroupIDs",
			relField: "GroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *meetingUserBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *meetingUserBuilder) MotionEditorList() *motionEditorBuilder {
	return &motionEditorBuilder{
		builder: builder[motionEditorBuilder, *motionEditorBuilder, MotionEditor, *MotionEditor]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionEditorIDs",
			relField: "MotionEditorList",
			many:     true,
			conv:     func(p *MotionEditor) MotionEditor { return *p },
		},
	}
}

func (b *meetingUserBuilder) MotionSubmitterList() *motionSubmitterBuilder {
	return &motionSubmitterBuilder{
		builder: builder[motionSubmitterBuilder, *motionSubmitterBuilder, MotionSubmitter, *MotionSubmitter]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionSubmitterIDs",
			relField: "MotionSubmitterList",
			many:     true,
			conv:     func(p *MotionSubmitter) MotionSubmitter { return *p },
		},
	}
}

func (b *meetingUserBuilder) MotionSupporterList() *motionSupporterBuilder {
	return &motionSupporterBuilder{
		builder: builder[motionSupporterBuilder, *motionSupporterBuilder, MotionSupporter, *MotionSupporter]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionSupporterIDs",
			relField: "MotionSupporterList",
			many:     true,
			conv:     func(p *MotionSupporter) MotionSupporter { return *p },
		},
	}
}

func (b *meetingUserBuilder) MotionWorkingGroupSpeakerList() *motionWorkingGroupSpeakerBuilder {
	return &motionWorkingGroupSpeakerBuilder{
		builder: builder[motionWorkingGroupSpeakerBuilder, *motionWorkingGroupSpeakerBuilder, MotionWorkingGroupSpeaker, *MotionWorkingGroupSpeaker]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionWorkingGroupSpeakerIDs",
			relField: "MotionWorkingGroupSpeakerList",
			many:     true,
			conv:     func(p *MotionWorkingGroupSpeaker) MotionWorkingGroupSpeaker { return *p },
		},
	}
}

func (b *meetingUserBuilder) PersonalNoteList() *personalNoteBuilder {
	return &personalNoteBuilder{
		builder: builder[personalNoteBuilder, *personalNoteBuilder, PersonalNote, *PersonalNote]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PersonalNoteIDs",
			relField: "PersonalNoteList",
			many:     true,
			conv:     func(p *PersonalNote) PersonalNote { return *p },
		},
	}
}

func (b *meetingUserBuilder) PollDelegatedEntitledUserList() *pollEntitledUserBuilder {
	return &pollEntitledUserBuilder{
		builder: builder[pollEntitledUserBuilder, *pollEntitledUserBuilder, PollEntitledUser, *PollEntitledUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollDelegatedEntitledUserIDs",
			relField: "PollDelegatedEntitledUserList",
			many:     true,
			conv:     func(p *PollEntitledUser) PollEntitledUser { return *p },
		},
	}
}

func (b *meetingUserBuilder) PollEntitledUserList() *pollEntitledUserBuilder {
	return &pollEntitledUserBuilder{
		builder: builder[pollEntitledUserBuilder, *pollEntitledUserBuilder, PollEntitledUser, *PollEntitledUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollEntitledUserIDs",
			relField: "PollEntitledUserList",
			many:     true,
			conv:     func(p *PollEntitledUser) PollEntitledUser { return *p },
		},
	}
}

func (b *meetingUserBuilder) PollOptionList() *pollOptionBuilder {
	return &pollOptionBuilder{
		builder: builder[pollOptionBuilder, *pollOptionBuilder, PollOption, *PollOption]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollOptionIDs",
			relField: "PollOptionList",
			many:     true,
			conv:     func(p *PollOption) PollOption { return *p },
		},
	}
}

func (b *meetingUserBuilder) RepresentedBallotList() *pollBallotUserBuilder {
	return &pollBallotUserBuilder{
		builder: builder[pollBallotUserBuilder, *pollBallotUserBuilder, PollBallotUser, *PollBallotUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "RepresentedBallotIDs",
			relField: "RepresentedBallotList",
			many:     true,
			conv:     func(p *PollBallotUser) PollBallotUser { return *p },
		},
	}
}

func (b *meetingUserBuilder) SpeakerList() *speakerBuilder {
	return &speakerBuilder{
		builder: builder[speakerBuilder, *speakerBuilder, Speaker, *Speaker]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SpeakerIDs",
			relField: "SpeakerList",
			many:     true,
			conv:     func(p *Speaker) Speaker { return *p },
		},
	}
}

func (b *meetingUserBuilder) StructureLevelList() *structureLevelBuilder {
	return &structureLevelBuilder{
		builder: builder[structureLevelBuilder, *structureLevelBuilder, StructureLevel, *StructureLevel]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StructureLevelIDs",
			relField: "StructureLevelList",
			many:     true,
			conv:     func(p *StructureLevel) StructureLevel { return *p },
		},
	}
}

func (b *meetingUserBuilder) User() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UserID",
			relField: "User",
			conv:     func(p *User) User { return *p },
		},
	}
}

func (b *meetingUserBuilder) VoteDelegatedToList() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "VoteDelegatedToIDs",
			relField: "VoteDelegatedToList",
			many:     true,
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *meetingUserBuilder) VoteDelegationsFromList() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "VoteDelegationsFromIDs",
			relField: "VoteDelegationsFromList",
			many:     true,
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (r *Fetch) MeetingUser(ids ...int) *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

// Motion has all fields from motion.
type Motion struct {
	AdditionalSubmitter                           string
	AgendaItemID                                  dsfetch.Maybe[int]
	AllDerivedMotionIDs                           []int
	AllOriginIDs                                  []int
	AmendmentIDs                                  []int
	AmendmentParagraphs                           json.RawMessage
	AttachmentMeetingMediafileIDs                 []int
	BlockID                                       dsfetch.Maybe[int]
	CategoryID                                    dsfetch.Maybe[int]
	CategoryWeight                                int
	ChangeRecommendationIDs                       []int
	CommentIDs                                    []int
	Created                                       int
	DerivedMotionIDs                              []int
	DiffVersion                                   string
	EditorIDs                                     []int
	Forwarded                                     int
	HistoryEntryIDs                               []int
	ID                                            int
	IDenticalMotionIDs                            []int
	LastModified                                  int
	LeadMotionID                                  dsfetch.Maybe[int]
	ListOfSpeakersID                              int
	MarkedForwarded                               bool
	MeetingID                                     int
	ModifiedFinalVersion                          string
	Number                                        string
	NumberValue                                   int
	OriginID                                      dsfetch.Maybe[int]
	OriginMeetingID                               dsfetch.Maybe[int]
	PersonalNoteIDs                               []int
	PollIDs                                       []int
	ProjectionIDs                                 []int
	Reason                                        string
	RecommendationExtension                       string
	RecommendationExtensionReferenceIDs           []string
	RecommendationID                              dsfetch.Maybe[int]
	ReferencedInMotionRecommendationExtensionIDs  []int
	ReferencedInMotionStateExtensionIDs           []int
	SequentialNumber                              int
	SortChildIDs                                  []int
	SortParentID                                  dsfetch.Maybe[int]
	SortWeight                                    int
	StartLineNumber                               int
	StateExtension                                string
	StateExtensionReferenceIDs                    []string
	StateID                                       int
	SubmitterIDs                                  []int
	SupporterIDs                                  []int
	TagIDs                                        []int
	Text                                          string
	TextHash                                      string
	Title                                         string
	WorkflowTimestamp                             int
	WorkingGroupSpeakerIDs                        []int
	AgendaItem                                    *dsfetch.Maybe[AgendaItem]
	AllDerivedMotionList                          []Motion
	AllOriginList                                 []Motion
	AmendmentList                                 []Motion
	AttachmentMeetingMediafileList                []MeetingMediafile
	Block                                         *dsfetch.Maybe[MotionBlock]
	Category                                      *dsfetch.Maybe[MotionCategory]
	ChangeRecommendationList                      []MotionChangeRecommendation
	CommentList                                   []MotionComment
	DerivedMotionList                             []Motion
	EditorList                                    []MotionEditor
	HistoryEntryList                              []HistoryEntry
	IDenticalMotionList                           []Motion
	LeadMotion                                    *dsfetch.Maybe[Motion]
	ListOfSpeakers                                *ListOfSpeakers
	Meeting                                       *Meeting
	Origin                                        *dsfetch.Maybe[Motion]
	OriginMeeting                                 *dsfetch.Maybe[Meeting]
	PersonalNoteList                              []PersonalNote
	PollList                                      []Poll
	ProjectionList                                []Projection
	Recommendation                                *dsfetch.Maybe[MotionState]
	ReferencedInMotionRecommendationExtensionList []Motion
	ReferencedInMotionStateExtensionList          []Motion
	SortChildList                                 []Motion
	SortParent                                    *dsfetch.Maybe[Motion]
	State                                         *MotionState
	SubmitterList                                 []MotionSubmitter
	SupporterList                                 []MotionSupporter
	TagList                                       []Tag
	WorkingGroupSpeakerList                       []MotionWorkingGroupSpeaker
}

type motionBuilder struct {
	builder[motionBuilder, *motionBuilder, Motion, *Motion]
}

func (b *motionBuilder) lazy(ds *Fetch, idI any) *Motion {
	id := idI.(int)
	c := Motion{}
	ds.Motion_AdditionalSubmitter(id).Lazy(&c.AdditionalSubmitter)
	ds.Motion_AgendaItemID(id).Lazy(&c.AgendaItemID)
	ds.Motion_AllDerivedMotionIDs(id).Lazy(&c.AllDerivedMotionIDs)
	ds.Motion_AllOriginIDs(id).Lazy(&c.AllOriginIDs)
	ds.Motion_AmendmentIDs(id).Lazy(&c.AmendmentIDs)
	ds.Motion_AmendmentParagraphs(id).Lazy(&c.AmendmentParagraphs)
	ds.Motion_AttachmentMeetingMediafileIDs(id).Lazy(&c.AttachmentMeetingMediafileIDs)
	ds.Motion_BlockID(id).Lazy(&c.BlockID)
	ds.Motion_CategoryID(id).Lazy(&c.CategoryID)
	ds.Motion_CategoryWeight(id).Lazy(&c.CategoryWeight)
	ds.Motion_ChangeRecommendationIDs(id).Lazy(&c.ChangeRecommendationIDs)
	ds.Motion_CommentIDs(id).Lazy(&c.CommentIDs)
	ds.Motion_Created(id).Lazy(&c.Created)
	ds.Motion_DerivedMotionIDs(id).Lazy(&c.DerivedMotionIDs)
	ds.Motion_DiffVersion(id).Lazy(&c.DiffVersion)
	ds.Motion_EditorIDs(id).Lazy(&c.EditorIDs)
	ds.Motion_Forwarded(id).Lazy(&c.Forwarded)
	ds.Motion_HistoryEntryIDs(id).Lazy(&c.HistoryEntryIDs)
	ds.Motion_ID(id).Lazy(&c.ID)
	ds.Motion_IDenticalMotionIDs(id).Lazy(&c.IDenticalMotionIDs)
	ds.Motion_LastModified(id).Lazy(&c.LastModified)
	ds.Motion_LeadMotionID(id).Lazy(&c.LeadMotionID)
	ds.Motion_ListOfSpeakersID(id).Lazy(&c.ListOfSpeakersID)
	ds.Motion_MarkedForwarded(id).Lazy(&c.MarkedForwarded)
	ds.Motion_MeetingID(id).Lazy(&c.MeetingID)
	ds.Motion_ModifiedFinalVersion(id).Lazy(&c.ModifiedFinalVersion)
	ds.Motion_Number(id).Lazy(&c.Number)
	ds.Motion_NumberValue(id).Lazy(&c.NumberValue)
	ds.Motion_OriginID(id).Lazy(&c.OriginID)
	ds.Motion_OriginMeetingID(id).Lazy(&c.OriginMeetingID)
	ds.Motion_PersonalNoteIDs(id).Lazy(&c.PersonalNoteIDs)
	ds.Motion_PollIDs(id).Lazy(&c.PollIDs)
	ds.Motion_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.Motion_Reason(id).Lazy(&c.Reason)
	ds.Motion_RecommendationExtension(id).Lazy(&c.RecommendationExtension)
	ds.Motion_RecommendationExtensionReferenceIDs(id).Lazy(&c.RecommendationExtensionReferenceIDs)
	ds.Motion_RecommendationID(id).Lazy(&c.RecommendationID)
	ds.Motion_ReferencedInMotionRecommendationExtensionIDs(id).Lazy(&c.ReferencedInMotionRecommendationExtensionIDs)
	ds.Motion_ReferencedInMotionStateExtensionIDs(id).Lazy(&c.ReferencedInMotionStateExtensionIDs)
	ds.Motion_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.Motion_SortChildIDs(id).Lazy(&c.SortChildIDs)
	ds.Motion_SortParentID(id).Lazy(&c.SortParentID)
	ds.Motion_SortWeight(id).Lazy(&c.SortWeight)
	ds.Motion_StartLineNumber(id).Lazy(&c.StartLineNumber)
	ds.Motion_StateExtension(id).Lazy(&c.StateExtension)
	ds.Motion_StateExtensionReferenceIDs(id).Lazy(&c.StateExtensionReferenceIDs)
	ds.Motion_StateID(id).Lazy(&c.StateID)
	ds.Motion_SubmitterIDs(id).Lazy(&c.SubmitterIDs)
	ds.Motion_SupporterIDs(id).Lazy(&c.SupporterIDs)
	ds.Motion_TagIDs(id).Lazy(&c.TagIDs)
	ds.Motion_Text(id).Lazy(&c.Text)
	ds.Motion_TextHash(id).Lazy(&c.TextHash)
	ds.Motion_Title(id).Lazy(&c.Title)
	ds.Motion_WorkflowTimestamp(id).Lazy(&c.WorkflowTimestamp)
	ds.Motion_WorkingGroupSpeakerIDs(id).Lazy(&c.WorkingGroupSpeakerIDs)
	return &c
}

func (b *motionBuilder) Preload(rel builderWrapperI) *motionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionBuilder) AgendaItem() *agendaItemBuilder {
	return &agendaItemBuilder{
		builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AgendaItemID",
			relField: "AgendaItem",
			conv:     func(p *AgendaItem) AgendaItem { return *p },
		},
	}
}

func (b *motionBuilder) AllDerivedMotionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AllDerivedMotionIDs",
			relField: "AllDerivedMotionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) AllOriginList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AllOriginIDs",
			relField: "AllOriginList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) AmendmentList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AmendmentIDs",
			relField: "AmendmentList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) AttachmentMeetingMediafileList() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AttachmentMeetingMediafileIDs",
			relField: "AttachmentMeetingMediafileList",
			many:     true,
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *motionBuilder) Block() *motionBlockBuilder {
	return &motionBlockBuilder{
		builder: builder[motionBlockBuilder, *motionBlockBuilder, MotionBlock, *MotionBlock]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "BlockID",
			relField: "Block",
			conv:     func(p *MotionBlock) MotionBlock { return *p },
		},
	}
}

func (b *motionBuilder) Category() *motionCategoryBuilder {
	return &motionCategoryBuilder{
		builder: builder[motionCategoryBuilder, *motionCategoryBuilder, MotionCategory, *MotionCategory]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CategoryID",
			relField: "Category",
			conv:     func(p *MotionCategory) MotionCategory { return *p },
		},
	}
}

func (b *motionBuilder) ChangeRecommendationList() *motionChangeRecommendationBuilder {
	return &motionChangeRecommendationBuilder{
		builder: builder[motionChangeRecommendationBuilder, *motionChangeRecommendationBuilder, MotionChangeRecommendation, *MotionChangeRecommendation]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChangeRecommendationIDs",
			relField: "ChangeRecommendationList",
			many:     true,
			conv:     func(p *MotionChangeRecommendation) MotionChangeRecommendation { return *p },
		},
	}
}

func (b *motionBuilder) CommentList() *motionCommentBuilder {
	return &motionCommentBuilder{
		builder: builder[motionCommentBuilder, *motionCommentBuilder, MotionComment, *MotionComment]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CommentIDs",
			relField: "CommentList",
			many:     true,
			conv:     func(p *MotionComment) MotionComment { return *p },
		},
	}
}

func (b *motionBuilder) DerivedMotionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DerivedMotionIDs",
			relField: "DerivedMotionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) EditorList() *motionEditorBuilder {
	return &motionEditorBuilder{
		builder: builder[motionEditorBuilder, *motionEditorBuilder, MotionEditor, *MotionEditor]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "EditorIDs",
			relField: "EditorList",
			many:     true,
			conv:     func(p *MotionEditor) MotionEditor { return *p },
		},
	}
}

func (b *motionBuilder) HistoryEntryList() *historyEntryBuilder {
	return &historyEntryBuilder{
		builder: builder[historyEntryBuilder, *historyEntryBuilder, HistoryEntry, *HistoryEntry]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "HistoryEntryIDs",
			relField: "HistoryEntryList",
			many:     true,
			conv:     func(p *HistoryEntry) HistoryEntry { return *p },
		},
	}
}

func (b *motionBuilder) IDenticalMotionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "IDenticalMotionIDs",
			relField: "IDenticalMotionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) LeadMotion() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "LeadMotionID",
			relField: "LeadMotion",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) ListOfSpeakers() *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersID",
			relField: "ListOfSpeakers",
			conv:     func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

func (b *motionBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionBuilder) Origin() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OriginID",
			relField: "Origin",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) OriginMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OriginMeetingID",
			relField: "OriginMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionBuilder) PersonalNoteList() *personalNoteBuilder {
	return &personalNoteBuilder{
		builder: builder[personalNoteBuilder, *personalNoteBuilder, PersonalNote, *PersonalNote]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PersonalNoteIDs",
			relField: "PersonalNoteList",
			many:     true,
			conv:     func(p *PersonalNote) PersonalNote { return *p },
		},
	}
}

func (b *motionBuilder) PollList() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollIDs",
			relField: "PollList",
			many:     true,
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (b *motionBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *motionBuilder) Recommendation() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "RecommendationID",
			relField: "Recommendation",
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (b *motionBuilder) ReferencedInMotionRecommendationExtensionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ReferencedInMotionRecommendationExtensionIDs",
			relField: "ReferencedInMotionRecommendationExtensionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) ReferencedInMotionStateExtensionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ReferencedInMotionStateExtensionIDs",
			relField: "ReferencedInMotionStateExtensionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) SortChildList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SortChildIDs",
			relField: "SortChildList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) SortParent() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SortParentID",
			relField: "SortParent",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBuilder) State() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StateID",
			relField: "State",
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (b *motionBuilder) SubmitterList() *motionSubmitterBuilder {
	return &motionSubmitterBuilder{
		builder: builder[motionSubmitterBuilder, *motionSubmitterBuilder, MotionSubmitter, *MotionSubmitter]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SubmitterIDs",
			relField: "SubmitterList",
			many:     true,
			conv:     func(p *MotionSubmitter) MotionSubmitter { return *p },
		},
	}
}

func (b *motionBuilder) SupporterList() *motionSupporterBuilder {
	return &motionSupporterBuilder{
		builder: builder[motionSupporterBuilder, *motionSupporterBuilder, MotionSupporter, *MotionSupporter]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SupporterIDs",
			relField: "SupporterList",
			many:     true,
			conv:     func(p *MotionSupporter) MotionSupporter { return *p },
		},
	}
}

func (b *motionBuilder) TagList() *tagBuilder {
	return &tagBuilder{
		builder: builder[tagBuilder, *tagBuilder, Tag, *Tag]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "TagIDs",
			relField: "TagList",
			many:     true,
			conv:     func(p *Tag) Tag { return *p },
		},
	}
}

func (b *motionBuilder) WorkingGroupSpeakerList() *motionWorkingGroupSpeakerBuilder {
	return &motionWorkingGroupSpeakerBuilder{
		builder: builder[motionWorkingGroupSpeakerBuilder, *motionWorkingGroupSpeakerBuilder, MotionWorkingGroupSpeaker, *MotionWorkingGroupSpeaker]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "WorkingGroupSpeakerIDs",
			relField: "WorkingGroupSpeakerList",
			many:     true,
			conv:     func(p *MotionWorkingGroupSpeaker) MotionWorkingGroupSpeaker { return *p },
		},
	}
}

func (r *Fetch) Motion(ids ...int) *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Motion) Motion { return *p },
		},
	}
}

// MotionBlock has all fields from motion_block.
type MotionBlock struct {
	AgendaItemID     dsfetch.Maybe[int]
	ID               int
	Internal         bool
	ListOfSpeakersID int
	MeetingID        int
	MotionIDs        []int
	ProjectionIDs    []int
	SequentialNumber int
	Title            string
	AgendaItem       *dsfetch.Maybe[AgendaItem]
	ListOfSpeakers   *ListOfSpeakers
	Meeting          *Meeting
	MotionList       []Motion
	ProjectionList   []Projection
}

type motionBlockBuilder struct {
	builder[motionBlockBuilder, *motionBlockBuilder, MotionBlock, *MotionBlock]
}

func (b *motionBlockBuilder) lazy(ds *Fetch, idI any) *MotionBlock {
	id := idI.(int)
	c := MotionBlock{}
	ds.MotionBlock_AgendaItemID(id).Lazy(&c.AgendaItemID)
	ds.MotionBlock_ID(id).Lazy(&c.ID)
	ds.MotionBlock_Internal(id).Lazy(&c.Internal)
	ds.MotionBlock_ListOfSpeakersID(id).Lazy(&c.ListOfSpeakersID)
	ds.MotionBlock_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionBlock_MotionIDs(id).Lazy(&c.MotionIDs)
	ds.MotionBlock_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.MotionBlock_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.MotionBlock_Title(id).Lazy(&c.Title)
	return &c
}

func (b *motionBlockBuilder) Preload(rel builderWrapperI) *motionBlockBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionBlockBuilder) AgendaItem() *agendaItemBuilder {
	return &agendaItemBuilder{
		builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AgendaItemID",
			relField: "AgendaItem",
			conv:     func(p *AgendaItem) AgendaItem { return *p },
		},
	}
}

func (b *motionBlockBuilder) ListOfSpeakers() *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersID",
			relField: "ListOfSpeakers",
			conv:     func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

func (b *motionBlockBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionBlockBuilder) MotionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionIDs",
			relField: "MotionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionBlockBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (r *Fetch) MotionBlock(ids ...int) *motionBlockBuilder {
	return &motionBlockBuilder{
		builder: builder[motionBlockBuilder, *motionBlockBuilder, MotionBlock, *MotionBlock]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionBlock) MotionBlock { return *p },
		},
	}
}

// MotionCategory has all fields from motion_category.
type MotionCategory struct {
	ChildIDs         []int
	ID               int
	Level            int
	MeetingID        int
	MotionIDs        []int
	Name             string
	ParentID         dsfetch.Maybe[int]
	Prefix           string
	SequentialNumber int
	Weight           int
	ChildList        []MotionCategory
	Meeting          *Meeting
	MotionList       []Motion
	Parent           *dsfetch.Maybe[MotionCategory]
}

type motionCategoryBuilder struct {
	builder[motionCategoryBuilder, *motionCategoryBuilder, MotionCategory, *MotionCategory]
}

func (b *motionCategoryBuilder) lazy(ds *Fetch, idI any) *MotionCategory {
	id := idI.(int)
	c := MotionCategory{}
	ds.MotionCategory_ChildIDs(id).Lazy(&c.ChildIDs)
	ds.MotionCategory_ID(id).Lazy(&c.ID)
	ds.MotionCategory_Level(id).Lazy(&c.Level)
	ds.MotionCategory_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionCategory_MotionIDs(id).Lazy(&c.MotionIDs)
	ds.MotionCategory_Name(id).Lazy(&c.Name)
	ds.MotionCategory_ParentID(id).Lazy(&c.ParentID)
	ds.MotionCategory_Prefix(id).Lazy(&c.Prefix)
	ds.MotionCategory_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.MotionCategory_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *motionCategoryBuilder) Preload(rel builderWrapperI) *motionCategoryBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionCategoryBuilder) ChildList() *motionCategoryBuilder {
	return &motionCategoryBuilder{
		builder: builder[motionCategoryBuilder, *motionCategoryBuilder, MotionCategory, *MotionCategory]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ChildIDs",
			relField: "ChildList",
			many:     true,
			conv:     func(p *MotionCategory) MotionCategory { return *p },
		},
	}
}

func (b *motionCategoryBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionCategoryBuilder) MotionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionIDs",
			relField: "MotionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionCategoryBuilder) Parent() *motionCategoryBuilder {
	return &motionCategoryBuilder{
		builder: builder[motionCategoryBuilder, *motionCategoryBuilder, MotionCategory, *MotionCategory]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ParentID",
			relField: "Parent",
			conv:     func(p *MotionCategory) MotionCategory { return *p },
		},
	}
}

func (r *Fetch) MotionCategory(ids ...int) *motionCategoryBuilder {
	return &motionCategoryBuilder{
		builder: builder[motionCategoryBuilder, *motionCategoryBuilder, MotionCategory, *MotionCategory]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionCategory) MotionCategory { return *p },
		},
	}
}

// MotionChangeRecommendation has all fields from motion_change_recommendation.
type MotionChangeRecommendation struct {
	CreationTime     int
	ID               int
	Internal         bool
	LineFrom         int
	LineTo           int
	MeetingID        int
	MotionID         int
	OtherDescription string
	Rejected         bool
	Text             string
	Type             dstypes.MotionChangeRecommendation_Type
	Meeting          *Meeting
	Motion           *Motion
}

type motionChangeRecommendationBuilder struct {
	builder[motionChangeRecommendationBuilder, *motionChangeRecommendationBuilder, MotionChangeRecommendation, *MotionChangeRecommendation]
}

func (b *motionChangeRecommendationBuilder) lazy(ds *Fetch, idI any) *MotionChangeRecommendation {
	id := idI.(int)
	c := MotionChangeRecommendation{}
	ds.MotionChangeRecommendation_CreationTime(id).Lazy(&c.CreationTime)
	ds.MotionChangeRecommendation_ID(id).Lazy(&c.ID)
	ds.MotionChangeRecommendation_Internal(id).Lazy(&c.Internal)
	ds.MotionChangeRecommendation_LineFrom(id).Lazy(&c.LineFrom)
	ds.MotionChangeRecommendation_LineTo(id).Lazy(&c.LineTo)
	ds.MotionChangeRecommendation_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionChangeRecommendation_MotionID(id).Lazy(&c.MotionID)
	ds.MotionChangeRecommendation_OtherDescription(id).Lazy(&c.OtherDescription)
	ds.MotionChangeRecommendation_Rejected(id).Lazy(&c.Rejected)
	ds.MotionChangeRecommendation_Text(id).Lazy(&c.Text)
	ds.MotionChangeRecommendation_Type(id).Lazy(&c.Type)
	return &c
}

func (b *motionChangeRecommendationBuilder) Preload(rel builderWrapperI) *motionChangeRecommendationBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionChangeRecommendationBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionChangeRecommendationBuilder) Motion() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionID",
			relField: "Motion",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (r *Fetch) MotionChangeRecommendation(ids ...int) *motionChangeRecommendationBuilder {
	return &motionChangeRecommendationBuilder{
		builder: builder[motionChangeRecommendationBuilder, *motionChangeRecommendationBuilder, MotionChangeRecommendation, *MotionChangeRecommendation]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionChangeRecommendation) MotionChangeRecommendation { return *p },
		},
	}
}

// MotionComment has all fields from motion_comment.
type MotionComment struct {
	Comment   string
	ID        int
	MeetingID int
	MotionID  int
	SectionID int
	Meeting   *Meeting
	Motion    *Motion
	Section   *MotionCommentSection
}

type motionCommentBuilder struct {
	builder[motionCommentBuilder, *motionCommentBuilder, MotionComment, *MotionComment]
}

func (b *motionCommentBuilder) lazy(ds *Fetch, idI any) *MotionComment {
	id := idI.(int)
	c := MotionComment{}
	ds.MotionComment_Comment(id).Lazy(&c.Comment)
	ds.MotionComment_ID(id).Lazy(&c.ID)
	ds.MotionComment_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionComment_MotionID(id).Lazy(&c.MotionID)
	ds.MotionComment_SectionID(id).Lazy(&c.SectionID)
	return &c
}

func (b *motionCommentBuilder) Preload(rel builderWrapperI) *motionCommentBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionCommentBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionCommentBuilder) Motion() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionID",
			relField: "Motion",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionCommentBuilder) Section() *motionCommentSectionBuilder {
	return &motionCommentSectionBuilder{
		builder: builder[motionCommentSectionBuilder, *motionCommentSectionBuilder, MotionCommentSection, *MotionCommentSection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SectionID",
			relField: "Section",
			conv:     func(p *MotionCommentSection) MotionCommentSection { return *p },
		},
	}
}

func (r *Fetch) MotionComment(ids ...int) *motionCommentBuilder {
	return &motionCommentBuilder{
		builder: builder[motionCommentBuilder, *motionCommentBuilder, MotionComment, *MotionComment]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionComment) MotionComment { return *p },
		},
	}
}

// MotionCommentSection has all fields from motion_comment_section.
type MotionCommentSection struct {
	CommentIDs        []int
	ID                int
	MeetingID         int
	Name              string
	ReadGroupIDs      []int
	SequentialNumber  int
	SubmitterCanWrite bool
	Weight            int
	WriteGroupIDs     []int
	CommentList       []MotionComment
	Meeting           *Meeting
	ReadGroupList     []Group
	WriteGroupList    []Group
}

type motionCommentSectionBuilder struct {
	builder[motionCommentSectionBuilder, *motionCommentSectionBuilder, MotionCommentSection, *MotionCommentSection]
}

func (b *motionCommentSectionBuilder) lazy(ds *Fetch, idI any) *MotionCommentSection {
	id := idI.(int)
	c := MotionCommentSection{}
	ds.MotionCommentSection_CommentIDs(id).Lazy(&c.CommentIDs)
	ds.MotionCommentSection_ID(id).Lazy(&c.ID)
	ds.MotionCommentSection_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionCommentSection_Name(id).Lazy(&c.Name)
	ds.MotionCommentSection_ReadGroupIDs(id).Lazy(&c.ReadGroupIDs)
	ds.MotionCommentSection_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.MotionCommentSection_SubmitterCanWrite(id).Lazy(&c.SubmitterCanWrite)
	ds.MotionCommentSection_Weight(id).Lazy(&c.Weight)
	ds.MotionCommentSection_WriteGroupIDs(id).Lazy(&c.WriteGroupIDs)
	return &c
}

func (b *motionCommentSectionBuilder) Preload(rel builderWrapperI) *motionCommentSectionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionCommentSectionBuilder) CommentList() *motionCommentBuilder {
	return &motionCommentBuilder{
		builder: builder[motionCommentBuilder, *motionCommentBuilder, MotionComment, *MotionComment]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CommentIDs",
			relField: "CommentList",
			many:     true,
			conv:     func(p *MotionComment) MotionComment { return *p },
		},
	}
}

func (b *motionCommentSectionBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionCommentSectionBuilder) ReadGroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ReadGroupIDs",
			relField: "ReadGroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *motionCommentSectionBuilder) WriteGroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "WriteGroupIDs",
			relField: "WriteGroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (r *Fetch) MotionCommentSection(ids ...int) *motionCommentSectionBuilder {
	return &motionCommentSectionBuilder{
		builder: builder[motionCommentSectionBuilder, *motionCommentSectionBuilder, MotionCommentSection, *MotionCommentSection]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionCommentSection) MotionCommentSection { return *p },
		},
	}
}

// MotionEditor has all fields from motion_editor.
type MotionEditor struct {
	ID            int
	MeetingID     int
	MeetingUserID dsfetch.Maybe[int]
	MotionID      int
	Weight        int
	Meeting       *Meeting
	MeetingUser   *dsfetch.Maybe[MeetingUser]
	Motion        *Motion
}

type motionEditorBuilder struct {
	builder[motionEditorBuilder, *motionEditorBuilder, MotionEditor, *MotionEditor]
}

func (b *motionEditorBuilder) lazy(ds *Fetch, idI any) *MotionEditor {
	id := idI.(int)
	c := MotionEditor{}
	ds.MotionEditor_ID(id).Lazy(&c.ID)
	ds.MotionEditor_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionEditor_MeetingUserID(id).Lazy(&c.MeetingUserID)
	ds.MotionEditor_MotionID(id).Lazy(&c.MotionID)
	ds.MotionEditor_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *motionEditorBuilder) Preload(rel builderWrapperI) *motionEditorBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionEditorBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionEditorBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *motionEditorBuilder) Motion() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionID",
			relField: "Motion",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (r *Fetch) MotionEditor(ids ...int) *motionEditorBuilder {
	return &motionEditorBuilder{
		builder: builder[motionEditorBuilder, *motionEditorBuilder, MotionEditor, *MotionEditor]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionEditor) MotionEditor { return *p },
		},
	}
}

// MotionState has all fields from motion_state.
type MotionState struct {
	AllowAmendmentForwarding         bool
	AllowCreatePoll                  bool
	AllowMotionForwarding            bool
	AllowSubmitterEdit               bool
	AllowSupport                     bool
	CssClass                         dstypes.MotionState_CssClass
	FirstStateOfWorkflowID           dsfetch.Maybe[int]
	ID                               int
	IsInternal                       bool
	MeetingID                        int
	MergeAmendmentIntoFinal          dstypes.MotionState_MergeAmendmentIntoFinal
	MotionIDs                        []int
	MotionRecommendationIDs          []int
	Name                             string
	NextStateIDs                     []int
	PreviousStateIDs                 []int
	RecommendationLabel              string
	Restrictions                     []string
	SetNumber                        bool
	SetWorkflowTimestamp             bool
	ShowRecommendationExtensionField bool
	ShowStateExtensionField          bool
	StateButtonLabel                 string
	SubmitterWithdrawBackIDs         []int
	SubmitterWithdrawStateID         dsfetch.Maybe[int]
	Weight                           int
	WorkflowID                       int
	FirstStateOfWorkflow             *dsfetch.Maybe[MotionWorkflow]
	Meeting                          *Meeting
	MotionList                       []Motion
	MotionRecommendationList         []Motion
	NextStateList                    []MotionState
	PreviousStateList                []MotionState
	SubmitterWithdrawBackList        []MotionState
	SubmitterWithdrawState           *dsfetch.Maybe[MotionState]
	Workflow                         *MotionWorkflow
}

type motionStateBuilder struct {
	builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]
}

func (b *motionStateBuilder) lazy(ds *Fetch, idI any) *MotionState {
	id := idI.(int)
	c := MotionState{}
	ds.MotionState_AllowAmendmentForwarding(id).Lazy(&c.AllowAmendmentForwarding)
	ds.MotionState_AllowCreatePoll(id).Lazy(&c.AllowCreatePoll)
	ds.MotionState_AllowMotionForwarding(id).Lazy(&c.AllowMotionForwarding)
	ds.MotionState_AllowSubmitterEdit(id).Lazy(&c.AllowSubmitterEdit)
	ds.MotionState_AllowSupport(id).Lazy(&c.AllowSupport)
	ds.MotionState_CssClass(id).Lazy(&c.CssClass)
	ds.MotionState_FirstStateOfWorkflowID(id).Lazy(&c.FirstStateOfWorkflowID)
	ds.MotionState_ID(id).Lazy(&c.ID)
	ds.MotionState_IsInternal(id).Lazy(&c.IsInternal)
	ds.MotionState_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionState_MergeAmendmentIntoFinal(id).Lazy(&c.MergeAmendmentIntoFinal)
	ds.MotionState_MotionIDs(id).Lazy(&c.MotionIDs)
	ds.MotionState_MotionRecommendationIDs(id).Lazy(&c.MotionRecommendationIDs)
	ds.MotionState_Name(id).Lazy(&c.Name)
	ds.MotionState_NextStateIDs(id).Lazy(&c.NextStateIDs)
	ds.MotionState_PreviousStateIDs(id).Lazy(&c.PreviousStateIDs)
	ds.MotionState_RecommendationLabel(id).Lazy(&c.RecommendationLabel)
	ds.MotionState_Restrictions(id).Lazy(&c.Restrictions)
	ds.MotionState_SetNumber(id).Lazy(&c.SetNumber)
	ds.MotionState_SetWorkflowTimestamp(id).Lazy(&c.SetWorkflowTimestamp)
	ds.MotionState_ShowRecommendationExtensionField(id).Lazy(&c.ShowRecommendationExtensionField)
	ds.MotionState_ShowStateExtensionField(id).Lazy(&c.ShowStateExtensionField)
	ds.MotionState_StateButtonLabel(id).Lazy(&c.StateButtonLabel)
	ds.MotionState_SubmitterWithdrawBackIDs(id).Lazy(&c.SubmitterWithdrawBackIDs)
	ds.MotionState_SubmitterWithdrawStateID(id).Lazy(&c.SubmitterWithdrawStateID)
	ds.MotionState_Weight(id).Lazy(&c.Weight)
	ds.MotionState_WorkflowID(id).Lazy(&c.WorkflowID)
	return &c
}

func (b *motionStateBuilder) Preload(rel builderWrapperI) *motionStateBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionStateBuilder) FirstStateOfWorkflow() *motionWorkflowBuilder {
	return &motionWorkflowBuilder{
		builder: builder[motionWorkflowBuilder, *motionWorkflowBuilder, MotionWorkflow, *MotionWorkflow]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FirstStateOfWorkflowID",
			relField: "FirstStateOfWorkflow",
			conv:     func(p *MotionWorkflow) MotionWorkflow { return *p },
		},
	}
}

func (b *motionStateBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionStateBuilder) MotionList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionIDs",
			relField: "MotionList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionStateBuilder) MotionRecommendationList() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionRecommendationIDs",
			relField: "MotionRecommendationList",
			many:     true,
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (b *motionStateBuilder) NextStateList() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "NextStateIDs",
			relField: "NextStateList",
			many:     true,
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (b *motionStateBuilder) PreviousStateList() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PreviousStateIDs",
			relField: "PreviousStateList",
			many:     true,
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (b *motionStateBuilder) SubmitterWithdrawBackList() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SubmitterWithdrawBackIDs",
			relField: "SubmitterWithdrawBackList",
			many:     true,
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (b *motionStateBuilder) SubmitterWithdrawState() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SubmitterWithdrawStateID",
			relField: "SubmitterWithdrawState",
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (b *motionStateBuilder) Workflow() *motionWorkflowBuilder {
	return &motionWorkflowBuilder{
		builder: builder[motionWorkflowBuilder, *motionWorkflowBuilder, MotionWorkflow, *MotionWorkflow]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "WorkflowID",
			relField: "Workflow",
			conv:     func(p *MotionWorkflow) MotionWorkflow { return *p },
		},
	}
}

func (r *Fetch) MotionState(ids ...int) *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionState) MotionState { return *p },
		},
	}
}

// MotionSubmitter has all fields from motion_submitter.
type MotionSubmitter struct {
	ID            int
	MeetingID     int
	MeetingUserID dsfetch.Maybe[int]
	MotionID      int
	Weight        int
	Meeting       *Meeting
	MeetingUser   *dsfetch.Maybe[MeetingUser]
	Motion        *Motion
}

type motionSubmitterBuilder struct {
	builder[motionSubmitterBuilder, *motionSubmitterBuilder, MotionSubmitter, *MotionSubmitter]
}

func (b *motionSubmitterBuilder) lazy(ds *Fetch, idI any) *MotionSubmitter {
	id := idI.(int)
	c := MotionSubmitter{}
	ds.MotionSubmitter_ID(id).Lazy(&c.ID)
	ds.MotionSubmitter_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionSubmitter_MeetingUserID(id).Lazy(&c.MeetingUserID)
	ds.MotionSubmitter_MotionID(id).Lazy(&c.MotionID)
	ds.MotionSubmitter_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *motionSubmitterBuilder) Preload(rel builderWrapperI) *motionSubmitterBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionSubmitterBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionSubmitterBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *motionSubmitterBuilder) Motion() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionID",
			relField: "Motion",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (r *Fetch) MotionSubmitter(ids ...int) *motionSubmitterBuilder {
	return &motionSubmitterBuilder{
		builder: builder[motionSubmitterBuilder, *motionSubmitterBuilder, MotionSubmitter, *MotionSubmitter]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionSubmitter) MotionSubmitter { return *p },
		},
	}
}

// MotionSupporter has all fields from motion_supporter.
type MotionSupporter struct {
	ID            int
	MeetingID     int
	MeetingUserID dsfetch.Maybe[int]
	MotionID      int
	Meeting       *Meeting
	MeetingUser   *dsfetch.Maybe[MeetingUser]
	Motion        *Motion
}

type motionSupporterBuilder struct {
	builder[motionSupporterBuilder, *motionSupporterBuilder, MotionSupporter, *MotionSupporter]
}

func (b *motionSupporterBuilder) lazy(ds *Fetch, idI any) *MotionSupporter {
	id := idI.(int)
	c := MotionSupporter{}
	ds.MotionSupporter_ID(id).Lazy(&c.ID)
	ds.MotionSupporter_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionSupporter_MeetingUserID(id).Lazy(&c.MeetingUserID)
	ds.MotionSupporter_MotionID(id).Lazy(&c.MotionID)
	return &c
}

func (b *motionSupporterBuilder) Preload(rel builderWrapperI) *motionSupporterBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionSupporterBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionSupporterBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *motionSupporterBuilder) Motion() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionID",
			relField: "Motion",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (r *Fetch) MotionSupporter(ids ...int) *motionSupporterBuilder {
	return &motionSupporterBuilder{
		builder: builder[motionSupporterBuilder, *motionSupporterBuilder, MotionSupporter, *MotionSupporter]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionSupporter) MotionSupporter { return *p },
		},
	}
}

// MotionWorkflow has all fields from motion_workflow.
type MotionWorkflow struct {
	DefaultAmendmentWorkflowMeetingID dsfetch.Maybe[int]
	DefaultWorkflowMeetingID          dsfetch.Maybe[int]
	FirstStateID                      int
	ID                                int
	MeetingID                         int
	Name                              string
	SequentialNumber                  int
	StateIDs                          []int
	DefaultAmendmentWorkflowMeeting   *dsfetch.Maybe[Meeting]
	DefaultWorkflowMeeting            *dsfetch.Maybe[Meeting]
	FirstState                        *MotionState
	Meeting                           *Meeting
	StateList                         []MotionState
}

type motionWorkflowBuilder struct {
	builder[motionWorkflowBuilder, *motionWorkflowBuilder, MotionWorkflow, *MotionWorkflow]
}

func (b *motionWorkflowBuilder) lazy(ds *Fetch, idI any) *MotionWorkflow {
	id := idI.(int)
	c := MotionWorkflow{}
	ds.MotionWorkflow_DefaultAmendmentWorkflowMeetingID(id).Lazy(&c.DefaultAmendmentWorkflowMeetingID)
	ds.MotionWorkflow_DefaultWorkflowMeetingID(id).Lazy(&c.DefaultWorkflowMeetingID)
	ds.MotionWorkflow_FirstStateID(id).Lazy(&c.FirstStateID)
	ds.MotionWorkflow_ID(id).Lazy(&c.ID)
	ds.MotionWorkflow_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionWorkflow_Name(id).Lazy(&c.Name)
	ds.MotionWorkflow_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.MotionWorkflow_StateIDs(id).Lazy(&c.StateIDs)
	return &c
}

func (b *motionWorkflowBuilder) Preload(rel builderWrapperI) *motionWorkflowBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionWorkflowBuilder) DefaultAmendmentWorkflowMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultAmendmentWorkflowMeetingID",
			relField: "DefaultAmendmentWorkflowMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionWorkflowBuilder) DefaultWorkflowMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DefaultWorkflowMeetingID",
			relField: "DefaultWorkflowMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionWorkflowBuilder) FirstState() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "FirstStateID",
			relField: "FirstState",
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (b *motionWorkflowBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionWorkflowBuilder) StateList() *motionStateBuilder {
	return &motionStateBuilder{
		builder: builder[motionStateBuilder, *motionStateBuilder, MotionState, *MotionState]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StateIDs",
			relField: "StateList",
			many:     true,
			conv:     func(p *MotionState) MotionState { return *p },
		},
	}
}

func (r *Fetch) MotionWorkflow(ids ...int) *motionWorkflowBuilder {
	return &motionWorkflowBuilder{
		builder: builder[motionWorkflowBuilder, *motionWorkflowBuilder, MotionWorkflow, *MotionWorkflow]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionWorkflow) MotionWorkflow { return *p },
		},
	}
}

// MotionWorkingGroupSpeaker has all fields from motion_working_group_speaker.
type MotionWorkingGroupSpeaker struct {
	ID            int
	MeetingID     int
	MeetingUserID dsfetch.Maybe[int]
	MotionID      int
	Weight        int
	Meeting       *Meeting
	MeetingUser   *dsfetch.Maybe[MeetingUser]
	Motion        *Motion
}

type motionWorkingGroupSpeakerBuilder struct {
	builder[motionWorkingGroupSpeakerBuilder, *motionWorkingGroupSpeakerBuilder, MotionWorkingGroupSpeaker, *MotionWorkingGroupSpeaker]
}

func (b *motionWorkingGroupSpeakerBuilder) lazy(ds *Fetch, idI any) *MotionWorkingGroupSpeaker {
	id := idI.(int)
	c := MotionWorkingGroupSpeaker{}
	ds.MotionWorkingGroupSpeaker_ID(id).Lazy(&c.ID)
	ds.MotionWorkingGroupSpeaker_MeetingID(id).Lazy(&c.MeetingID)
	ds.MotionWorkingGroupSpeaker_MeetingUserID(id).Lazy(&c.MeetingUserID)
	ds.MotionWorkingGroupSpeaker_MotionID(id).Lazy(&c.MotionID)
	ds.MotionWorkingGroupSpeaker_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *motionWorkingGroupSpeakerBuilder) Preload(rel builderWrapperI) *motionWorkingGroupSpeakerBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *motionWorkingGroupSpeakerBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *motionWorkingGroupSpeakerBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *motionWorkingGroupSpeakerBuilder) Motion() *motionBuilder {
	return &motionBuilder{
		builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MotionID",
			relField: "Motion",
			conv:     func(p *Motion) Motion { return *p },
		},
	}
}

func (r *Fetch) MotionWorkingGroupSpeaker(ids ...int) *motionWorkingGroupSpeakerBuilder {
	return &motionWorkingGroupSpeakerBuilder{
		builder: builder[motionWorkingGroupSpeakerBuilder, *motionWorkingGroupSpeakerBuilder, MotionWorkingGroupSpeaker, *MotionWorkingGroupSpeaker]{
			ids:   ids,
			fetch: r,
			conv:  func(p *MotionWorkingGroupSpeaker) MotionWorkingGroupSpeaker { return *p },
		},
	}
}

// Organization has all fields from organization.
type Organization struct {
	ActiveMeetingIDs                        []int
	ArchivedMeetingIDs                      []int
	CommitteeIDs                            []int
	DefaultLanguage                         dstypes.Languages
	Description                             string
	DisableForwardWithAttachments           bool
	EnableAnonymous                         bool
	EnableChat                              bool
	EnableElectronicVoting                  bool
	GenderIDs                               []int
	ID                                      int
	IDmCommitteeManagementKey               string
	IDmIDentityKey                          string
	IDmMapperIDs                            []int
	IDmOrganizationManagementKey            string
	LegalNotice                             string
	LimitOfMeetings                         int
	LimitOfUsers                            int
	LoginText                               string
	MediafileIDs                            []int
	Name                                    string
	OrganizationTagIDs                      []int
	PrivacyPolicy                           string
	PublishedMediafileIDs                   []int
	RequireDuplicateFrom                    bool
	ResetPasswordVerboseErrors              bool
	RestrictEditForwardCommittees           bool
	RestrictEditingSameLevelCommitteeAdmins bool
	SamlAttrMapping                         json.RawMessage
	SamlEnabled                             bool
	SamlLoginButtonText                     string
	SamlMetadataIDp                         string
	SamlMetadataSp                          string
	SamlPrivateKey                          string
	TemplateMeetingIDs                      []int
	ThemeID                                 int
	ThemeIDs                                []int
	TimeZone                                string
	Url                                     string
	UserIDs                                 []int
	UsersEmailBody                          string
	UsersEmailReplyto                       string
	UsersEmailSender                        string
	UsersEmailSubject                       string
	ActiveMeetingList                       []Meeting
	ArchivedMeetingList                     []Meeting
	CommitteeList                           []Committee
	GenderList                              []Gender
	IDmMapperList                           []IDmMapper
	MediafileList                           []Mediafile
	OrganizationTagList                     []OrganizationTag
	PublishedMediafileList                  []Mediafile
	TemplateMeetingList                     []Meeting
	Theme                                   *Theme
	ThemeList                               []Theme
	UserList                                []User
}

type organizationBuilder struct {
	builder[organizationBuilder, *organizationBuilder, Organization, *Organization]
}

func (b *organizationBuilder) lazy(ds *Fetch, idI any) *Organization {
	id := idI.(int)
	c := Organization{}
	ds.Organization_ActiveMeetingIDs(id).Lazy(&c.ActiveMeetingIDs)
	ds.Organization_ArchivedMeetingIDs(id).Lazy(&c.ArchivedMeetingIDs)
	ds.Organization_CommitteeIDs(id).Lazy(&c.CommitteeIDs)
	ds.Organization_DefaultLanguage(id).Lazy(&c.DefaultLanguage)
	ds.Organization_Description(id).Lazy(&c.Description)
	ds.Organization_DisableForwardWithAttachments(id).Lazy(&c.DisableForwardWithAttachments)
	ds.Organization_EnableAnonymous(id).Lazy(&c.EnableAnonymous)
	ds.Organization_EnableChat(id).Lazy(&c.EnableChat)
	ds.Organization_EnableElectronicVoting(id).Lazy(&c.EnableElectronicVoting)
	ds.Organization_GenderIDs(id).Lazy(&c.GenderIDs)
	ds.Organization_ID(id).Lazy(&c.ID)
	ds.Organization_IDmCommitteeManagementKey(id).Lazy(&c.IDmCommitteeManagementKey)
	ds.Organization_IDmIDentityKey(id).Lazy(&c.IDmIDentityKey)
	ds.Organization_IDmMapperIDs(id).Lazy(&c.IDmMapperIDs)
	ds.Organization_IDmOrganizationManagementKey(id).Lazy(&c.IDmOrganizationManagementKey)
	ds.Organization_LegalNotice(id).Lazy(&c.LegalNotice)
	ds.Organization_LimitOfMeetings(id).Lazy(&c.LimitOfMeetings)
	ds.Organization_LimitOfUsers(id).Lazy(&c.LimitOfUsers)
	ds.Organization_LoginText(id).Lazy(&c.LoginText)
	ds.Organization_MediafileIDs(id).Lazy(&c.MediafileIDs)
	ds.Organization_Name(id).Lazy(&c.Name)
	ds.Organization_OrganizationTagIDs(id).Lazy(&c.OrganizationTagIDs)
	ds.Organization_PrivacyPolicy(id).Lazy(&c.PrivacyPolicy)
	ds.Organization_PublishedMediafileIDs(id).Lazy(&c.PublishedMediafileIDs)
	ds.Organization_RequireDuplicateFrom(id).Lazy(&c.RequireDuplicateFrom)
	ds.Organization_ResetPasswordVerboseErrors(id).Lazy(&c.ResetPasswordVerboseErrors)
	ds.Organization_RestrictEditForwardCommittees(id).Lazy(&c.RestrictEditForwardCommittees)
	ds.Organization_RestrictEditingSameLevelCommitteeAdmins(id).Lazy(&c.RestrictEditingSameLevelCommitteeAdmins)
	ds.Organization_SamlAttrMapping(id).Lazy(&c.SamlAttrMapping)
	ds.Organization_SamlEnabled(id).Lazy(&c.SamlEnabled)
	ds.Organization_SamlLoginButtonText(id).Lazy(&c.SamlLoginButtonText)
	ds.Organization_SamlMetadataIDp(id).Lazy(&c.SamlMetadataIDp)
	ds.Organization_SamlMetadataSp(id).Lazy(&c.SamlMetadataSp)
	ds.Organization_SamlPrivateKey(id).Lazy(&c.SamlPrivateKey)
	ds.Organization_TemplateMeetingIDs(id).Lazy(&c.TemplateMeetingIDs)
	ds.Organization_ThemeID(id).Lazy(&c.ThemeID)
	ds.Organization_ThemeIDs(id).Lazy(&c.ThemeIDs)
	ds.Organization_TimeZone(id).Lazy(&c.TimeZone)
	ds.Organization_Url(id).Lazy(&c.Url)
	ds.Organization_UserIDs(id).Lazy(&c.UserIDs)
	ds.Organization_UsersEmailBody(id).Lazy(&c.UsersEmailBody)
	ds.Organization_UsersEmailReplyto(id).Lazy(&c.UsersEmailReplyto)
	ds.Organization_UsersEmailSender(id).Lazy(&c.UsersEmailSender)
	ds.Organization_UsersEmailSubject(id).Lazy(&c.UsersEmailSubject)
	return &c
}

func (b *organizationBuilder) Preload(rel builderWrapperI) *organizationBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *organizationBuilder) ActiveMeetingList() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ActiveMeetingIDs",
			relField: "ActiveMeetingList",
			many:     true,
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *organizationBuilder) ArchivedMeetingList() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ArchivedMeetingIDs",
			relField: "ArchivedMeetingList",
			many:     true,
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *organizationBuilder) CommitteeList() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CommitteeIDs",
			relField: "CommitteeList",
			many:     true,
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *organizationBuilder) GenderList() *genderBuilder {
	return &genderBuilder{
		builder: builder[genderBuilder, *genderBuilder, Gender, *Gender]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "GenderIDs",
			relField: "GenderList",
			many:     true,
			conv:     func(p *Gender) Gender { return *p },
		},
	}
}

func (b *organizationBuilder) IDmMapperList() *iDmMapperBuilder {
	return &iDmMapperBuilder{
		builder: builder[iDmMapperBuilder, *iDmMapperBuilder, IDmMapper, *IDmMapper]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "IDmMapperIDs",
			relField: "IDmMapperList",
			many:     true,
			conv:     func(p *IDmMapper) IDmMapper { return *p },
		},
	}
}

func (b *organizationBuilder) MediafileList() *mediafileBuilder {
	return &mediafileBuilder{
		builder: builder[mediafileBuilder, *mediafileBuilder, Mediafile, *Mediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MediafileIDs",
			relField: "MediafileList",
			many:     true,
			conv:     func(p *Mediafile) Mediafile { return *p },
		},
	}
}

func (b *organizationBuilder) OrganizationTagList() *organizationTagBuilder {
	return &organizationTagBuilder{
		builder: builder[organizationTagBuilder, *organizationTagBuilder, OrganizationTag, *OrganizationTag]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationTagIDs",
			relField: "OrganizationTagList",
			many:     true,
			conv:     func(p *OrganizationTag) OrganizationTag { return *p },
		},
	}
}

func (b *organizationBuilder) PublishedMediafileList() *mediafileBuilder {
	return &mediafileBuilder{
		builder: builder[mediafileBuilder, *mediafileBuilder, Mediafile, *Mediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PublishedMediafileIDs",
			relField: "PublishedMediafileList",
			many:     true,
			conv:     func(p *Mediafile) Mediafile { return *p },
		},
	}
}

func (b *organizationBuilder) TemplateMeetingList() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "TemplateMeetingIDs",
			relField: "TemplateMeetingList",
			many:     true,
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *organizationBuilder) Theme() *themeBuilder {
	return &themeBuilder{
		builder: builder[themeBuilder, *themeBuilder, Theme, *Theme]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ThemeID",
			relField: "Theme",
			conv:     func(p *Theme) Theme { return *p },
		},
	}
}

func (b *organizationBuilder) ThemeList() *themeBuilder {
	return &themeBuilder{
		builder: builder[themeBuilder, *themeBuilder, Theme, *Theme]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ThemeIDs",
			relField: "ThemeList",
			many:     true,
			conv:     func(p *Theme) Theme { return *p },
		},
	}
}

func (b *organizationBuilder) UserList() *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UserIDs",
			relField: "UserList",
			many:     true,
			conv:     func(p *User) User { return *p },
		},
	}
}

func (r *Fetch) Organization(ids ...int) *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Organization) Organization { return *p },
		},
	}
}

// OrganizationTag has all fields from organization_tag.
type OrganizationTag struct {
	Color          string
	ID             int
	Name           string
	OrganizationID int
	TaggedIDs      []string
	Organization   *Organization
}

type organizationTagBuilder struct {
	builder[organizationTagBuilder, *organizationTagBuilder, OrganizationTag, *OrganizationTag]
}

func (b *organizationTagBuilder) lazy(ds *Fetch, idI any) *OrganizationTag {
	id := idI.(int)
	c := OrganizationTag{}
	ds.OrganizationTag_Color(id).Lazy(&c.Color)
	ds.OrganizationTag_ID(id).Lazy(&c.ID)
	ds.OrganizationTag_Name(id).Lazy(&c.Name)
	ds.OrganizationTag_OrganizationID(id).Lazy(&c.OrganizationID)
	ds.OrganizationTag_TaggedIDs(id).Lazy(&c.TaggedIDs)
	return &c
}

func (b *organizationTagBuilder) Preload(rel builderWrapperI) *organizationTagBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *organizationTagBuilder) Organization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationID",
			relField: "Organization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (r *Fetch) OrganizationTag(ids ...int) *organizationTagBuilder {
	return &organizationTagBuilder{
		builder: builder[organizationTagBuilder, *organizationTagBuilder, OrganizationTag, *OrganizationTag]{
			ids:   ids,
			fetch: r,
			conv:  func(p *OrganizationTag) OrganizationTag { return *p },
		},
	}
}

// PersonalNote has all fields from personal_note.
type PersonalNote struct {
	ContentObjectID string
	ID              int
	MeetingID       int
	MeetingUserID   int
	Note            string
	Star            bool
	ContentObject   PersonalNoteContentObjectUnion
	Meeting         *Meeting
	MeetingUser     *MeetingUser
}

type personalNoteBuilder struct {
	builder[personalNoteBuilder, *personalNoteBuilder, PersonalNote, *PersonalNote]
}

func (b *personalNoteBuilder) lazy(ds *Fetch, idI any) *PersonalNote {
	id := idI.(int)
	c := PersonalNote{}
	ds.PersonalNote_ContentObjectID(id).Lazy(&c.ContentObjectID)
	ds.PersonalNote_ID(id).Lazy(&c.ID)
	ds.PersonalNote_MeetingID(id).Lazy(&c.MeetingID)
	ds.PersonalNote_MeetingUserID(id).Lazy(&c.MeetingUserID)
	ds.PersonalNote_Note(id).Lazy(&c.Note)
	ds.PersonalNote_Star(id).Lazy(&c.Star)
	return &c
}

func (b *personalNoteBuilder) Preload(rel builderWrapperI) *personalNoteBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *personalNoteBuilder) ContentObject() *personalNoteContentObjectUnionBuilder {
	return &personalNoteContentObjectUnionBuilder{
		builder: builder[personalNoteContentObjectUnionBuilder, *personalNoteContentObjectUnionBuilder, PersonalNoteContentObjectUnion, PersonalNoteContentObjectUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ContentObjectID",
			relField: "ContentObject",
			conv:     func(u PersonalNoteContentObjectUnion) PersonalNoteContentObjectUnion { return u },
		},
	}
}

type PersonalNoteContentObjectUnion interface {
	isPersonalNoteContentObjectUnion()
}

func (*Motion) isPersonalNoteContentObjectUnion() {}

type personalNoteContentObjectUnionBuilder struct {
	builder[personalNoteContentObjectUnionBuilder, *personalNoteContentObjectUnionBuilder, PersonalNoteContentObjectUnion, PersonalNoteContentObjectUnion]
}

func (b *personalNoteContentObjectUnionBuilder) lazy(ds *Fetch, id any) PersonalNoteContentObjectUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "motion":
		builder := &motionBuilder{
			builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
				fetch: ds,
				conv:  func(p *Motion) Motion { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *personalNoteContentObjectUnionBuilder) Preload(rel builderWrapperI) *personalNoteContentObjectUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *personalNoteBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *personalNoteBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (r *Fetch) PersonalNote(ids ...int) *personalNoteBuilder {
	return &personalNoteBuilder{
		builder: builder[personalNoteBuilder, *personalNoteBuilder, PersonalNote, *PersonalNote]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PersonalNote) PersonalNote { return *p },
		},
	}
}

// PointOfOrderCategory has all fields from point_of_order_category.
type PointOfOrderCategory struct {
	ID          int
	MeetingID   int
	Rank        int
	SpeakerIDs  []int
	Text        string
	Meeting     *Meeting
	SpeakerList []Speaker
}

type pointOfOrderCategoryBuilder struct {
	builder[pointOfOrderCategoryBuilder, *pointOfOrderCategoryBuilder, PointOfOrderCategory, *PointOfOrderCategory]
}

func (b *pointOfOrderCategoryBuilder) lazy(ds *Fetch, idI any) *PointOfOrderCategory {
	id := idI.(int)
	c := PointOfOrderCategory{}
	ds.PointOfOrderCategory_ID(id).Lazy(&c.ID)
	ds.PointOfOrderCategory_MeetingID(id).Lazy(&c.MeetingID)
	ds.PointOfOrderCategory_Rank(id).Lazy(&c.Rank)
	ds.PointOfOrderCategory_SpeakerIDs(id).Lazy(&c.SpeakerIDs)
	ds.PointOfOrderCategory_Text(id).Lazy(&c.Text)
	return &c
}

func (b *pointOfOrderCategoryBuilder) Preload(rel builderWrapperI) *pointOfOrderCategoryBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pointOfOrderCategoryBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *pointOfOrderCategoryBuilder) SpeakerList() *speakerBuilder {
	return &speakerBuilder{
		builder: builder[speakerBuilder, *speakerBuilder, Speaker, *Speaker]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SpeakerIDs",
			relField: "SpeakerList",
			many:     true,
			conv:     func(p *Speaker) Speaker { return *p },
		},
	}
}

func (r *Fetch) PointOfOrderCategory(ids ...int) *pointOfOrderCategoryBuilder {
	return &pointOfOrderCategoryBuilder{
		builder: builder[pointOfOrderCategoryBuilder, *pointOfOrderCategoryBuilder, PointOfOrderCategory, *PointOfOrderCategory]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PointOfOrderCategory) PointOfOrderCategory { return *p },
		},
	}
}

// Poll has all fields from poll.
type Poll struct {
	AllowEmpty        bool
	AllowInvalid      bool
	AllowVoteSplit    bool
	Anonymized        bool
	BallotIDs         []int
	BallotUserIDs     []int
	ConfigID          string
	ContentObjectID   string
	EntitledGroupIDs  []int
	EntitledUserIDs   []int
	ID                int
	LiveVotingEnabled bool
	MeetingID         int
	OptionIDs         []int
	ProjectionIDs     []int
	Published         bool
	Result            string
	SequentialNumber  int
	State             dstypes.Poll_State
	Title             string
	Visibility        dstypes.PollVisibility
	BallotList        []PollBallot
	BallotUserList    []PollBallotUser
	Config            PollConfigUnion
	ContentObject     PollContentObjectUnion
	EntitledGroupList []Group
	EntitledUserList  []PollEntitledUser
	Meeting           *Meeting
	OptionList        []PollOption
	ProjectionList    []Projection
}

type pollBuilder struct {
	builder[pollBuilder, *pollBuilder, Poll, *Poll]
}

func (b *pollBuilder) lazy(ds *Fetch, idI any) *Poll {
	id := idI.(int)
	c := Poll{}
	ds.Poll_AllowEmpty(id).Lazy(&c.AllowEmpty)
	ds.Poll_AllowInvalid(id).Lazy(&c.AllowInvalid)
	ds.Poll_AllowVoteSplit(id).Lazy(&c.AllowVoteSplit)
	ds.Poll_Anonymized(id).Lazy(&c.Anonymized)
	ds.Poll_BallotIDs(id).Lazy(&c.BallotIDs)
	ds.Poll_BallotUserIDs(id).Lazy(&c.BallotUserIDs)
	ds.Poll_ConfigID(id).Lazy(&c.ConfigID)
	ds.Poll_ContentObjectID(id).Lazy(&c.ContentObjectID)
	ds.Poll_EntitledGroupIDs(id).Lazy(&c.EntitledGroupIDs)
	ds.Poll_EntitledUserIDs(id).Lazy(&c.EntitledUserIDs)
	ds.Poll_ID(id).Lazy(&c.ID)
	ds.Poll_LiveVotingEnabled(id).Lazy(&c.LiveVotingEnabled)
	ds.Poll_MeetingID(id).Lazy(&c.MeetingID)
	ds.Poll_OptionIDs(id).Lazy(&c.OptionIDs)
	ds.Poll_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.Poll_Published(id).Lazy(&c.Published)
	ds.Poll_Result(id).Lazy(&c.Result)
	ds.Poll_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.Poll_State(id).Lazy(&c.State)
	ds.Poll_Title(id).Lazy(&c.Title)
	ds.Poll_Visibility(id).Lazy(&c.Visibility)
	return &c
}

func (b *pollBuilder) Preload(rel builderWrapperI) *pollBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollBuilder) BallotList() *pollBallotBuilder {
	return &pollBallotBuilder{
		builder: builder[pollBallotBuilder, *pollBallotBuilder, PollBallot, *PollBallot]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "BallotIDs",
			relField: "BallotList",
			many:     true,
			conv:     func(p *PollBallot) PollBallot { return *p },
		},
	}
}

func (b *pollBuilder) BallotUserList() *pollBallotUserBuilder {
	return &pollBallotUserBuilder{
		builder: builder[pollBallotUserBuilder, *pollBallotUserBuilder, PollBallotUser, *PollBallotUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "BallotUserIDs",
			relField: "BallotUserList",
			many:     true,
			conv:     func(p *PollBallotUser) PollBallotUser { return *p },
		},
	}
}

func (b *pollBuilder) Config() *pollConfigUnionBuilder {
	return &pollConfigUnionBuilder{
		builder: builder[pollConfigUnionBuilder, *pollConfigUnionBuilder, PollConfigUnion, PollConfigUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ConfigID",
			relField: "Config",
			conv:     func(u PollConfigUnion) PollConfigUnion { return u },
		},
	}
}

type PollConfigUnion interface {
	isPollConfigUnion()
}

func (*PollConfigApproval) isPollConfigUnion()       {}
func (*PollConfigSelection) isPollConfigUnion()      {}
func (*PollConfigRatingScore) isPollConfigUnion()    {}
func (*PollConfigRatingApproval) isPollConfigUnion() {}
func (*PollConfigStvScottish) isPollConfigUnion()    {}

type pollConfigUnionBuilder struct {
	builder[pollConfigUnionBuilder, *pollConfigUnionBuilder, PollConfigUnion, PollConfigUnion]
}

func (b *pollConfigUnionBuilder) lazy(ds *Fetch, id any) PollConfigUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "poll_config_approval":
		builder := &pollConfigApprovalBuilder{
			builder: builder[pollConfigApprovalBuilder, *pollConfigApprovalBuilder, PollConfigApproval, *PollConfigApproval]{
				fetch: ds,
				conv:  func(p *PollConfigApproval) PollConfigApproval { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "poll_config_selection":
		builder := &pollConfigSelectionBuilder{
			builder: builder[pollConfigSelectionBuilder, *pollConfigSelectionBuilder, PollConfigSelection, *PollConfigSelection]{
				fetch: ds,
				conv:  func(p *PollConfigSelection) PollConfigSelection { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "poll_config_rating_score":
		builder := &pollConfigRatingScoreBuilder{
			builder: builder[pollConfigRatingScoreBuilder, *pollConfigRatingScoreBuilder, PollConfigRatingScore, *PollConfigRatingScore]{
				fetch: ds,
				conv:  func(p *PollConfigRatingScore) PollConfigRatingScore { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "poll_config_rating_approval":
		builder := &pollConfigRatingApprovalBuilder{
			builder: builder[pollConfigRatingApprovalBuilder, *pollConfigRatingApprovalBuilder, PollConfigRatingApproval, *PollConfigRatingApproval]{
				fetch: ds,
				conv:  func(p *PollConfigRatingApproval) PollConfigRatingApproval { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "poll_config_stv_scottish":
		builder := &pollConfigStvScottishBuilder{
			builder: builder[pollConfigStvScottishBuilder, *pollConfigStvScottishBuilder, PollConfigStvScottish, *PollConfigStvScottish]{
				fetch: ds,
				conv:  func(p *PollConfigStvScottish) PollConfigStvScottish { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *pollConfigUnionBuilder) Preload(rel builderWrapperI) *pollConfigUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollBuilder) ContentObject() *pollContentObjectUnionBuilder {
	return &pollContentObjectUnionBuilder{
		builder: builder[pollContentObjectUnionBuilder, *pollContentObjectUnionBuilder, PollContentObjectUnion, PollContentObjectUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ContentObjectID",
			relField: "ContentObject",
			conv:     func(u PollContentObjectUnion) PollContentObjectUnion { return u },
		},
	}
}

type PollContentObjectUnion interface {
	isPollContentObjectUnion()
}

func (*Motion) isPollContentObjectUnion()     {}
func (*Assignment) isPollContentObjectUnion() {}
func (*Topic) isPollContentObjectUnion()      {}

type pollContentObjectUnionBuilder struct {
	builder[pollContentObjectUnionBuilder, *pollContentObjectUnionBuilder, PollContentObjectUnion, PollContentObjectUnion]
}

func (b *pollContentObjectUnionBuilder) lazy(ds *Fetch, id any) PollContentObjectUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "motion":
		builder := &motionBuilder{
			builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
				fetch: ds,
				conv:  func(p *Motion) Motion { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "assignment":
		builder := &assignmentBuilder{
			builder: builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]{
				fetch: ds,
				conv:  func(p *Assignment) Assignment { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "topic":
		builder := &topicBuilder{
			builder: builder[topicBuilder, *topicBuilder, Topic, *Topic]{
				fetch: ds,
				conv:  func(p *Topic) Topic { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *pollContentObjectUnionBuilder) Preload(rel builderWrapperI) *pollContentObjectUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollBuilder) EntitledGroupList() *groupBuilder {
	return &groupBuilder{
		builder: builder[groupBuilder, *groupBuilder, Group, *Group]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "EntitledGroupIDs",
			relField: "EntitledGroupList",
			many:     true,
			conv:     func(p *Group) Group { return *p },
		},
	}
}

func (b *pollBuilder) EntitledUserList() *pollEntitledUserBuilder {
	return &pollEntitledUserBuilder{
		builder: builder[pollEntitledUserBuilder, *pollEntitledUserBuilder, PollEntitledUser, *PollEntitledUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "EntitledUserIDs",
			relField: "EntitledUserList",
			many:     true,
			conv:     func(p *PollEntitledUser) PollEntitledUser { return *p },
		},
	}
}

func (b *pollBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *pollBuilder) OptionList() *pollOptionBuilder {
	return &pollOptionBuilder{
		builder: builder[pollOptionBuilder, *pollOptionBuilder, PollOption, *PollOption]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OptionIDs",
			relField: "OptionList",
			many:     true,
			conv:     func(p *PollOption) PollOption { return *p },
		},
	}
}

func (b *pollBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (r *Fetch) Poll(ids ...int) *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Poll) Poll { return *p },
		},
	}
}

// PollBallot has all fields from poll_ballot.
type PollBallot struct {
	ID               int
	PollBallotUserID dsfetch.Maybe[int]
	PollID           int
	Split            bool
	Value            string
	Weight           decimal.Decimal
	PollBallotUser   *dsfetch.Maybe[PollBallotUser]
	Poll             *Poll
}

type pollBallotBuilder struct {
	builder[pollBallotBuilder, *pollBallotBuilder, PollBallot, *PollBallot]
}

func (b *pollBallotBuilder) lazy(ds *Fetch, idI any) *PollBallot {
	id := idI.(int)
	c := PollBallot{}
	ds.PollBallot_ID(id).Lazy(&c.ID)
	ds.PollBallot_PollBallotUserID(id).Lazy(&c.PollBallotUserID)
	ds.PollBallot_PollID(id).Lazy(&c.PollID)
	ds.PollBallot_Split(id).Lazy(&c.Split)
	ds.PollBallot_Value(id).Lazy(&c.Value)
	ds.PollBallot_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *pollBallotBuilder) Preload(rel builderWrapperI) *pollBallotBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollBallotBuilder) PollBallotUser() *pollBallotUserBuilder {
	return &pollBallotUserBuilder{
		builder: builder[pollBallotUserBuilder, *pollBallotUserBuilder, PollBallotUser, *PollBallotUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollBallotUserID",
			relField: "PollBallotUser",
			conv:     func(p *PollBallotUser) PollBallotUser { return *p },
		},
	}
}

func (b *pollBallotBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (r *Fetch) PollBallot(ids ...int) *pollBallotBuilder {
	return &pollBallotBuilder{
		builder: builder[pollBallotBuilder, *pollBallotBuilder, PollBallot, *PollBallot]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollBallot) PollBallot { return *p },
		},
	}
}

// PollBallotUser has all fields from poll_ballot_user.
type PollBallotUser struct {
	ActingMeetingUserID      dsfetch.Maybe[int]
	ID                       int
	PollBallotID             dsfetch.Maybe[int]
	PollID                   int
	RepresentedMeetingUserID dsfetch.Maybe[int]
	ActingMeetingUser        *dsfetch.Maybe[MeetingUser]
	PollBallot               *dsfetch.Maybe[PollBallot]
	Poll                     *Poll
	RepresentedMeetingUser   *dsfetch.Maybe[MeetingUser]
}

type pollBallotUserBuilder struct {
	builder[pollBallotUserBuilder, *pollBallotUserBuilder, PollBallotUser, *PollBallotUser]
}

func (b *pollBallotUserBuilder) lazy(ds *Fetch, idI any) *PollBallotUser {
	id := idI.(int)
	c := PollBallotUser{}
	ds.PollBallotUser_ActingMeetingUserID(id).Lazy(&c.ActingMeetingUserID)
	ds.PollBallotUser_ID(id).Lazy(&c.ID)
	ds.PollBallotUser_PollBallotID(id).Lazy(&c.PollBallotID)
	ds.PollBallotUser_PollID(id).Lazy(&c.PollID)
	ds.PollBallotUser_RepresentedMeetingUserID(id).Lazy(&c.RepresentedMeetingUserID)
	return &c
}

func (b *pollBallotUserBuilder) Preload(rel builderWrapperI) *pollBallotUserBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollBallotUserBuilder) ActingMeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ActingMeetingUserID",
			relField: "ActingMeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *pollBallotUserBuilder) PollBallot() *pollBallotBuilder {
	return &pollBallotBuilder{
		builder: builder[pollBallotBuilder, *pollBallotBuilder, PollBallot, *PollBallot]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollBallotID",
			relField: "PollBallot",
			conv:     func(p *PollBallot) PollBallot { return *p },
		},
	}
}

func (b *pollBallotUserBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (b *pollBallotUserBuilder) RepresentedMeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "RepresentedMeetingUserID",
			relField: "RepresentedMeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (r *Fetch) PollBallotUser(ids ...int) *pollBallotUserBuilder {
	return &pollBallotUserBuilder{
		builder: builder[pollBallotUserBuilder, *pollBallotUserBuilder, PollBallotUser, *PollBallotUser]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollBallotUser) PollBallotUser { return *p },
		},
	}
}

// PollConfigApproval has all fields from poll_config_approval.
type PollConfigApproval struct {
	AllowAbstain          bool
	ID                    int
	OnehundredPercentBase dstypes.PollConfigApproval_OnehundredPercentBase
	PollID                int
	RequiredMajority      dstypes.RequiredMajority
	Poll                  *Poll
}

type pollConfigApprovalBuilder struct {
	builder[pollConfigApprovalBuilder, *pollConfigApprovalBuilder, PollConfigApproval, *PollConfigApproval]
}

func (b *pollConfigApprovalBuilder) lazy(ds *Fetch, idI any) *PollConfigApproval {
	id := idI.(int)
	c := PollConfigApproval{}
	ds.PollConfigApproval_AllowAbstain(id).Lazy(&c.AllowAbstain)
	ds.PollConfigApproval_ID(id).Lazy(&c.ID)
	ds.PollConfigApproval_OnehundredPercentBase(id).Lazy(&c.OnehundredPercentBase)
	ds.PollConfigApproval_PollID(id).Lazy(&c.PollID)
	ds.PollConfigApproval_RequiredMajority(id).Lazy(&c.RequiredMajority)
	return &c
}

func (b *pollConfigApprovalBuilder) Preload(rel builderWrapperI) *pollConfigApprovalBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollConfigApprovalBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (r *Fetch) PollConfigApproval(ids ...int) *pollConfigApprovalBuilder {
	return &pollConfigApprovalBuilder{
		builder: builder[pollConfigApprovalBuilder, *pollConfigApprovalBuilder, PollConfigApproval, *PollConfigApproval]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollConfigApproval) PollConfigApproval { return *p },
		},
	}
}

// PollConfigRatingApproval has all fields from poll_config_rating_approval.
type PollConfigRatingApproval struct {
	AllowAbstain          bool
	ID                    int
	MaxOptionsAmount      int
	MaxYesAmount          int
	MinOptionsAmount      int
	OnehundredPercentBase dstypes.PollConfigRatingApproval_OnehundredPercentBase
	PollID                int
	RequiredMajority      dstypes.RequiredMajority
	Poll                  *Poll
}

type pollConfigRatingApprovalBuilder struct {
	builder[pollConfigRatingApprovalBuilder, *pollConfigRatingApprovalBuilder, PollConfigRatingApproval, *PollConfigRatingApproval]
}

func (b *pollConfigRatingApprovalBuilder) lazy(ds *Fetch, idI any) *PollConfigRatingApproval {
	id := idI.(int)
	c := PollConfigRatingApproval{}
	ds.PollConfigRatingApproval_AllowAbstain(id).Lazy(&c.AllowAbstain)
	ds.PollConfigRatingApproval_ID(id).Lazy(&c.ID)
	ds.PollConfigRatingApproval_MaxOptionsAmount(id).Lazy(&c.MaxOptionsAmount)
	ds.PollConfigRatingApproval_MaxYesAmount(id).Lazy(&c.MaxYesAmount)
	ds.PollConfigRatingApproval_MinOptionsAmount(id).Lazy(&c.MinOptionsAmount)
	ds.PollConfigRatingApproval_OnehundredPercentBase(id).Lazy(&c.OnehundredPercentBase)
	ds.PollConfigRatingApproval_PollID(id).Lazy(&c.PollID)
	ds.PollConfigRatingApproval_RequiredMajority(id).Lazy(&c.RequiredMajority)
	return &c
}

func (b *pollConfigRatingApprovalBuilder) Preload(rel builderWrapperI) *pollConfigRatingApprovalBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollConfigRatingApprovalBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (r *Fetch) PollConfigRatingApproval(ids ...int) *pollConfigRatingApprovalBuilder {
	return &pollConfigRatingApprovalBuilder{
		builder: builder[pollConfigRatingApprovalBuilder, *pollConfigRatingApprovalBuilder, PollConfigRatingApproval, *PollConfigRatingApproval]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollConfigRatingApproval) PollConfigRatingApproval { return *p },
		},
	}
}

// PollConfigRatingScore has all fields from poll_config_rating_score.
type PollConfigRatingScore struct {
	ID                    int
	MaxOptionsAmount      int
	MaxVoteSum            int
	MaxVotesPerOption     int
	MinOptionsAmount      int
	MinVoteSum            int
	OnehundredPercentBase dstypes.PollConfigRatingScore_OnehundredPercentBase
	PollID                int
	RequiredMajority      dstypes.RequiredMajoritySelection
	Poll                  *Poll
}

type pollConfigRatingScoreBuilder struct {
	builder[pollConfigRatingScoreBuilder, *pollConfigRatingScoreBuilder, PollConfigRatingScore, *PollConfigRatingScore]
}

func (b *pollConfigRatingScoreBuilder) lazy(ds *Fetch, idI any) *PollConfigRatingScore {
	id := idI.(int)
	c := PollConfigRatingScore{}
	ds.PollConfigRatingScore_ID(id).Lazy(&c.ID)
	ds.PollConfigRatingScore_MaxOptionsAmount(id).Lazy(&c.MaxOptionsAmount)
	ds.PollConfigRatingScore_MaxVoteSum(id).Lazy(&c.MaxVoteSum)
	ds.PollConfigRatingScore_MaxVotesPerOption(id).Lazy(&c.MaxVotesPerOption)
	ds.PollConfigRatingScore_MinOptionsAmount(id).Lazy(&c.MinOptionsAmount)
	ds.PollConfigRatingScore_MinVoteSum(id).Lazy(&c.MinVoteSum)
	ds.PollConfigRatingScore_OnehundredPercentBase(id).Lazy(&c.OnehundredPercentBase)
	ds.PollConfigRatingScore_PollID(id).Lazy(&c.PollID)
	ds.PollConfigRatingScore_RequiredMajority(id).Lazy(&c.RequiredMajority)
	return &c
}

func (b *pollConfigRatingScoreBuilder) Preload(rel builderWrapperI) *pollConfigRatingScoreBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollConfigRatingScoreBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (r *Fetch) PollConfigRatingScore(ids ...int) *pollConfigRatingScoreBuilder {
	return &pollConfigRatingScoreBuilder{
		builder: builder[pollConfigRatingScoreBuilder, *pollConfigRatingScoreBuilder, PollConfigRatingScore, *PollConfigRatingScore]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollConfigRatingScore) PollConfigRatingScore { return *p },
		},
	}
}

// PollConfigSelection has all fields from poll_config_selection.
type PollConfigSelection struct {
	AllowNota             bool
	DisplayChart          string
	ID                    int
	MaxOptionsAmount      int
	MinOptionsAmount      int
	OnehundredPercentBase dstypes.PollConfigSelection_OnehundredPercentBase
	PollID                int
	RequiredMajority      dstypes.RequiredMajoritySelection
	StrikeOut             bool
	Poll                  *Poll
}

type pollConfigSelectionBuilder struct {
	builder[pollConfigSelectionBuilder, *pollConfigSelectionBuilder, PollConfigSelection, *PollConfigSelection]
}

func (b *pollConfigSelectionBuilder) lazy(ds *Fetch, idI any) *PollConfigSelection {
	id := idI.(int)
	c := PollConfigSelection{}
	ds.PollConfigSelection_AllowNota(id).Lazy(&c.AllowNota)
	ds.PollConfigSelection_DisplayChart(id).Lazy(&c.DisplayChart)
	ds.PollConfigSelection_ID(id).Lazy(&c.ID)
	ds.PollConfigSelection_MaxOptionsAmount(id).Lazy(&c.MaxOptionsAmount)
	ds.PollConfigSelection_MinOptionsAmount(id).Lazy(&c.MinOptionsAmount)
	ds.PollConfigSelection_OnehundredPercentBase(id).Lazy(&c.OnehundredPercentBase)
	ds.PollConfigSelection_PollID(id).Lazy(&c.PollID)
	ds.PollConfigSelection_RequiredMajority(id).Lazy(&c.RequiredMajority)
	ds.PollConfigSelection_StrikeOut(id).Lazy(&c.StrikeOut)
	return &c
}

func (b *pollConfigSelectionBuilder) Preload(rel builderWrapperI) *pollConfigSelectionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollConfigSelectionBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (r *Fetch) PollConfigSelection(ids ...int) *pollConfigSelectionBuilder {
	return &pollConfigSelectionBuilder{
		builder: builder[pollConfigSelectionBuilder, *pollConfigSelectionBuilder, PollConfigSelection, *PollConfigSelection]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollConfigSelection) PollConfigSelection { return *p },
		},
	}
}

// PollConfigStvScottish has all fields from poll_config_stv_scottish.
type PollConfigStvScottish struct {
	ID     int
	PollID int
	Posts  int
	Poll   *Poll
}

type pollConfigStvScottishBuilder struct {
	builder[pollConfigStvScottishBuilder, *pollConfigStvScottishBuilder, PollConfigStvScottish, *PollConfigStvScottish]
}

func (b *pollConfigStvScottishBuilder) lazy(ds *Fetch, idI any) *PollConfigStvScottish {
	id := idI.(int)
	c := PollConfigStvScottish{}
	ds.PollConfigStvScottish_ID(id).Lazy(&c.ID)
	ds.PollConfigStvScottish_PollID(id).Lazy(&c.PollID)
	ds.PollConfigStvScottish_Posts(id).Lazy(&c.Posts)
	return &c
}

func (b *pollConfigStvScottishBuilder) Preload(rel builderWrapperI) *pollConfigStvScottishBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollConfigStvScottishBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (r *Fetch) PollConfigStvScottish(ids ...int) *pollConfigStvScottishBuilder {
	return &pollConfigStvScottishBuilder{
		builder: builder[pollConfigStvScottishBuilder, *pollConfigStvScottishBuilder, PollConfigStvScottish, *PollConfigStvScottish]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollConfigStvScottish) PollConfigStvScottish { return *p },
		},
	}
}

// PollEntitledUser has all fields from poll_entitled_user.
type PollEntitledUser struct {
	DelegatedMeetingUserID  dsfetch.Maybe[int]
	ID                      int
	MeetingUserID           dsfetch.Maybe[int]
	OriginalDelegatedUserID int
	OriginalUserID          int
	PollID                  int
	Present                 bool
	DelegatedMeetingUser    *dsfetch.Maybe[MeetingUser]
	MeetingUser             *dsfetch.Maybe[MeetingUser]
	Poll                    *Poll
}

type pollEntitledUserBuilder struct {
	builder[pollEntitledUserBuilder, *pollEntitledUserBuilder, PollEntitledUser, *PollEntitledUser]
}

func (b *pollEntitledUserBuilder) lazy(ds *Fetch, idI any) *PollEntitledUser {
	id := idI.(int)
	c := PollEntitledUser{}
	ds.PollEntitledUser_DelegatedMeetingUserID(id).Lazy(&c.DelegatedMeetingUserID)
	ds.PollEntitledUser_ID(id).Lazy(&c.ID)
	ds.PollEntitledUser_MeetingUserID(id).Lazy(&c.MeetingUserID)
	ds.PollEntitledUser_OriginalDelegatedUserID(id).Lazy(&c.OriginalDelegatedUserID)
	ds.PollEntitledUser_OriginalUserID(id).Lazy(&c.OriginalUserID)
	ds.PollEntitledUser_PollID(id).Lazy(&c.PollID)
	ds.PollEntitledUser_Present(id).Lazy(&c.Present)
	return &c
}

func (b *pollEntitledUserBuilder) Preload(rel builderWrapperI) *pollEntitledUserBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollEntitledUserBuilder) DelegatedMeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "DelegatedMeetingUserID",
			relField: "DelegatedMeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *pollEntitledUserBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *pollEntitledUserBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (r *Fetch) PollEntitledUser(ids ...int) *pollEntitledUserBuilder {
	return &pollEntitledUserBuilder{
		builder: builder[pollEntitledUserBuilder, *pollEntitledUserBuilder, PollEntitledUser, *PollEntitledUser]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollEntitledUser) PollEntitledUser { return *p },
		},
	}
}

// PollOption has all fields from poll_option.
type PollOption struct {
	ContentObjectID dsfetch.Maybe[string]
	ID              int
	PollID          int
	Text            string
	Weight          int
	ContentObject   PollOptionContentObjectUnion
	Poll            *Poll
}

type pollOptionBuilder struct {
	builder[pollOptionBuilder, *pollOptionBuilder, PollOption, *PollOption]
}

func (b *pollOptionBuilder) lazy(ds *Fetch, idI any) *PollOption {
	id := idI.(int)
	c := PollOption{}
	ds.PollOption_ContentObjectID(id).Lazy(&c.ContentObjectID)
	ds.PollOption_ID(id).Lazy(&c.ID)
	ds.PollOption_PollID(id).Lazy(&c.PollID)
	ds.PollOption_Text(id).Lazy(&c.Text)
	ds.PollOption_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *pollOptionBuilder) Preload(rel builderWrapperI) *pollOptionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollOptionBuilder) ContentObject() *pollOptionContentObjectUnionBuilder {
	return &pollOptionContentObjectUnionBuilder{
		builder: builder[pollOptionContentObjectUnionBuilder, *pollOptionContentObjectUnionBuilder, PollOptionContentObjectUnion, PollOptionContentObjectUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ContentObjectID",
			relField: "ContentObject",
			conv:     func(u PollOptionContentObjectUnion) PollOptionContentObjectUnion { return u },
		},
	}
}

type PollOptionContentObjectUnion interface {
	isPollOptionContentObjectUnion()
}

func (*MeetingUser) isPollOptionContentObjectUnion() {}
func (*User) isPollOptionContentObjectUnion()        {}

type pollOptionContentObjectUnionBuilder struct {
	builder[pollOptionContentObjectUnionBuilder, *pollOptionContentObjectUnionBuilder, PollOptionContentObjectUnion, PollOptionContentObjectUnion]
}

func (b *pollOptionContentObjectUnionBuilder) lazy(ds *Fetch, id any) PollOptionContentObjectUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "meeting_user":
		builder := &meetingUserBuilder{
			builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
				fetch: ds,
				conv:  func(p *MeetingUser) MeetingUser { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "user":
		builder := &userBuilder{
			builder: builder[userBuilder, *userBuilder, User, *User]{
				fetch: ds,
				conv:  func(p *User) User { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *pollOptionContentObjectUnionBuilder) Preload(rel builderWrapperI) *pollOptionContentObjectUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *pollOptionBuilder) Poll() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollID",
			relField: "Poll",
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (r *Fetch) PollOption(ids ...int) *pollOptionBuilder {
	return &pollOptionBuilder{
		builder: builder[pollOptionBuilder, *pollOptionBuilder, PollOption, *PollOption]{
			ids:   ids,
			fetch: r,
			conv:  func(p *PollOption) PollOption { return *p },
		},
	}
}

// Projection has all fields from projection.
type Projection struct {
	ContentObjectID    string
	CurrentProjectorID dsfetch.Maybe[int]
	HistoryProjectorID dsfetch.Maybe[int]
	ID                 int
	MeetingID          int
	Options            json.RawMessage
	PreviewProjectorID dsfetch.Maybe[int]
	Stable             bool
	Type               string
	Weight             int
	ContentObject      ProjectionContentObjectUnion
	CurrentProjector   *dsfetch.Maybe[Projector]
	HistoryProjector   *dsfetch.Maybe[Projector]
	Meeting            *Meeting
	PreviewProjector   *dsfetch.Maybe[Projector]
}

type projectionBuilder struct {
	builder[projectionBuilder, *projectionBuilder, Projection, *Projection]
}

func (b *projectionBuilder) lazy(ds *Fetch, idI any) *Projection {
	id := idI.(int)
	c := Projection{}
	ds.Projection_ContentObjectID(id).Lazy(&c.ContentObjectID)
	ds.Projection_CurrentProjectorID(id).Lazy(&c.CurrentProjectorID)
	ds.Projection_HistoryProjectorID(id).Lazy(&c.HistoryProjectorID)
	ds.Projection_ID(id).Lazy(&c.ID)
	ds.Projection_MeetingID(id).Lazy(&c.MeetingID)
	ds.Projection_Options(id).Lazy(&c.Options)
	ds.Projection_PreviewProjectorID(id).Lazy(&c.PreviewProjectorID)
	ds.Projection_Stable(id).Lazy(&c.Stable)
	ds.Projection_Type(id).Lazy(&c.Type)
	ds.Projection_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *projectionBuilder) Preload(rel builderWrapperI) *projectionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *projectionBuilder) ContentObject() *projectionContentObjectUnionBuilder {
	return &projectionContentObjectUnionBuilder{
		builder: builder[projectionContentObjectUnionBuilder, *projectionContentObjectUnionBuilder, ProjectionContentObjectUnion, ProjectionContentObjectUnion]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ContentObjectID",
			relField: "ContentObject",
			conv:     func(u ProjectionContentObjectUnion) ProjectionContentObjectUnion { return u },
		},
	}
}

type ProjectionContentObjectUnion interface {
	isProjectionContentObjectUnion()
}

func (*Meeting) isProjectionContentObjectUnion()            {}
func (*Motion) isProjectionContentObjectUnion()             {}
func (*MeetingMediafile) isProjectionContentObjectUnion()   {}
func (*ListOfSpeakers) isProjectionContentObjectUnion()     {}
func (*MotionBlock) isProjectionContentObjectUnion()        {}
func (*Assignment) isProjectionContentObjectUnion()         {}
func (*AgendaItem) isProjectionContentObjectUnion()         {}
func (*Topic) isProjectionContentObjectUnion()              {}
func (*Poll) isProjectionContentObjectUnion()               {}
func (*ProjectorMessage) isProjectionContentObjectUnion()   {}
func (*ProjectorCountdown) isProjectionContentObjectUnion() {}

type projectionContentObjectUnionBuilder struct {
	builder[projectionContentObjectUnionBuilder, *projectionContentObjectUnionBuilder, ProjectionContentObjectUnion, ProjectionContentObjectUnion]
}

func (b *projectionContentObjectUnionBuilder) lazy(ds *Fetch, id any) ProjectionContentObjectUnion {
	fqid, ok := id.(string)
	if !ok {
		return nil
	}

	collection, idStr, ok := strings.Cut(fqid, "/")
	if !ok {
		return nil
	}

	intId, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	switch collection {
	case "meeting":
		builder := &meetingBuilder{
			builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
				fetch: ds,
				conv:  func(p *Meeting) Meeting { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "motion":
		builder := &motionBuilder{
			builder: builder[motionBuilder, *motionBuilder, Motion, *Motion]{
				fetch: ds,
				conv:  func(p *Motion) Motion { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "meeting_mediafile":
		builder := &meetingMediafileBuilder{
			builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
				fetch: ds,
				conv:  func(p *MeetingMediafile) MeetingMediafile { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "list_of_speakers":
		builder := &listOfSpeakersBuilder{
			builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
				fetch: ds,
				conv:  func(p *ListOfSpeakers) ListOfSpeakers { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "motion_block":
		builder := &motionBlockBuilder{
			builder: builder[motionBlockBuilder, *motionBlockBuilder, MotionBlock, *MotionBlock]{
				fetch: ds,
				conv:  func(p *MotionBlock) MotionBlock { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "assignment":
		builder := &assignmentBuilder{
			builder: builder[assignmentBuilder, *assignmentBuilder, Assignment, *Assignment]{
				fetch: ds,
				conv:  func(p *Assignment) Assignment { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "agenda_item":
		builder := &agendaItemBuilder{
			builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
				fetch: ds,
				conv:  func(p *AgendaItem) AgendaItem { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "topic":
		builder := &topicBuilder{
			builder: builder[topicBuilder, *topicBuilder, Topic, *Topic]{
				fetch: ds,
				conv:  func(p *Topic) Topic { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "poll":
		builder := &pollBuilder{
			builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
				fetch: ds,
				conv:  func(p *Poll) Poll { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "projector_message":
		builder := &projectorMessageBuilder{
			builder: builder[projectorMessageBuilder, *projectorMessageBuilder, ProjectorMessage, *ProjectorMessage]{
				fetch: ds,
				conv:  func(p *ProjectorMessage) ProjectorMessage { return *p },
			},
		}
		return builder.lazy(ds, intId)
	case "projector_countdown":
		builder := &projectorCountdownBuilder{
			builder: builder[projectorCountdownBuilder, *projectorCountdownBuilder, ProjectorCountdown, *ProjectorCountdown]{
				fetch: ds,
				conv:  func(p *ProjectorCountdown) ProjectorCountdown { return *p },
			},
		}
		return builder.lazy(ds, intId)
	}

	return nil
}

func (b *projectionContentObjectUnionBuilder) Preload(rel builderWrapperI) *projectionContentObjectUnionBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *projectionBuilder) CurrentProjector() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CurrentProjectorID",
			relField: "CurrentProjector",
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *projectionBuilder) HistoryProjector() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "HistoryProjectorID",
			relField: "HistoryProjector",
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (b *projectionBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectionBuilder) PreviewProjector() *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PreviewProjectorID",
			relField: "PreviewProjector",
			conv:     func(p *Projector) Projector { return *p },
		},
	}
}

func (r *Fetch) Projection(ids ...int) *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Projection) Projection { return *p },
		},
	}
}

// Projector has all fields from projector.
type Projector struct {
	AspectRatioDenominator                             int
	AspectRatioNumerator                               int
	BackgroundColor                                    string
	ChyronBackgroundColor                              string
	ChyronBackgroundColor2                             string
	ChyronFontColor                                    string
	ChyronFontColor2                                   string
	Color                                              string
	CurrentProjectionIDs                               []int
	HeaderBackgroundColor                              string
	HeaderFontColor                                    string
	HeaderH1Color                                      string
	HistoryProjectionIDs                               []int
	ID                                                 int
	IsInternal                                         bool
	MeetingID                                          int
	Name                                               string
	PreviewProjectionIDs                               []int
	Scale                                              int
	Scroll                                             int
	SequentialNumber                                   int
	ShowClock                                          bool
	ShowHeaderFooter                                   bool
	ShowLogo                                           bool
	ShowTitle                                          bool
	UsedAsDefaultProjectorForAgendaItemListInMeetingID dsfetch.Maybe[int]
	UsedAsDefaultProjectorForAmendmentInMeetingID      dsfetch.Maybe[int]
	UsedAsDefaultProjectorForAssignmentInMeetingID     dsfetch.Maybe[int]
	UsedAsDefaultProjectorForAssignmentPollInMeetingID dsfetch.Maybe[int]
	UsedAsDefaultProjectorForCountdownInMeetingID      dsfetch.Maybe[int]
	UsedAsDefaultProjectorForCurrentLosInMeetingID     dsfetch.Maybe[int]
	UsedAsDefaultProjectorForListOfSpeakersInMeetingID dsfetch.Maybe[int]
	UsedAsDefaultProjectorForMediafileInMeetingID      dsfetch.Maybe[int]
	UsedAsDefaultProjectorForMessageInMeetingID        dsfetch.Maybe[int]
	UsedAsDefaultProjectorForMotionBlockInMeetingID    dsfetch.Maybe[int]
	UsedAsDefaultProjectorForMotionInMeetingID         dsfetch.Maybe[int]
	UsedAsDefaultProjectorForMotionPollInMeetingID     dsfetch.Maybe[int]
	UsedAsDefaultProjectorForTopicInMeetingID          dsfetch.Maybe[int]
	UsedAsDefaultProjectorForTopicPollInMeetingID      dsfetch.Maybe[int]
	UsedAsReferenceProjectorMeetingID                  dsfetch.Maybe[int]
	Width                                              int
	CurrentProjectionList                              []Projection
	HistoryProjectionList                              []Projection
	Meeting                                            *Meeting
	PreviewProjectionList                              []Projection
	UsedAsDefaultProjectorForAgendaItemListInMeeting   *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForAmendmentInMeeting        *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForAssignmentInMeeting       *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForAssignmentPollInMeeting   *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForCountdownInMeeting        *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForCurrentLosInMeeting       *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForListOfSpeakersInMeeting   *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForMediafileInMeeting        *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForMessageInMeeting          *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForMotionBlockInMeeting      *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForMotionInMeeting           *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForMotionPollInMeeting       *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForTopicInMeeting            *dsfetch.Maybe[Meeting]
	UsedAsDefaultProjectorForTopicPollInMeeting        *dsfetch.Maybe[Meeting]
	UsedAsReferenceProjectorMeeting                    *dsfetch.Maybe[Meeting]
}

type projectorBuilder struct {
	builder[projectorBuilder, *projectorBuilder, Projector, *Projector]
}

func (b *projectorBuilder) lazy(ds *Fetch, idI any) *Projector {
	id := idI.(int)
	c := Projector{}
	ds.Projector_AspectRatioDenominator(id).Lazy(&c.AspectRatioDenominator)
	ds.Projector_AspectRatioNumerator(id).Lazy(&c.AspectRatioNumerator)
	ds.Projector_BackgroundColor(id).Lazy(&c.BackgroundColor)
	ds.Projector_ChyronBackgroundColor(id).Lazy(&c.ChyronBackgroundColor)
	ds.Projector_ChyronBackgroundColor2(id).Lazy(&c.ChyronBackgroundColor2)
	ds.Projector_ChyronFontColor(id).Lazy(&c.ChyronFontColor)
	ds.Projector_ChyronFontColor2(id).Lazy(&c.ChyronFontColor2)
	ds.Projector_Color(id).Lazy(&c.Color)
	ds.Projector_CurrentProjectionIDs(id).Lazy(&c.CurrentProjectionIDs)
	ds.Projector_HeaderBackgroundColor(id).Lazy(&c.HeaderBackgroundColor)
	ds.Projector_HeaderFontColor(id).Lazy(&c.HeaderFontColor)
	ds.Projector_HeaderH1Color(id).Lazy(&c.HeaderH1Color)
	ds.Projector_HistoryProjectionIDs(id).Lazy(&c.HistoryProjectionIDs)
	ds.Projector_ID(id).Lazy(&c.ID)
	ds.Projector_IsInternal(id).Lazy(&c.IsInternal)
	ds.Projector_MeetingID(id).Lazy(&c.MeetingID)
	ds.Projector_Name(id).Lazy(&c.Name)
	ds.Projector_PreviewProjectionIDs(id).Lazy(&c.PreviewProjectionIDs)
	ds.Projector_Scale(id).Lazy(&c.Scale)
	ds.Projector_Scroll(id).Lazy(&c.Scroll)
	ds.Projector_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.Projector_ShowClock(id).Lazy(&c.ShowClock)
	ds.Projector_ShowHeaderFooter(id).Lazy(&c.ShowHeaderFooter)
	ds.Projector_ShowLogo(id).Lazy(&c.ShowLogo)
	ds.Projector_ShowTitle(id).Lazy(&c.ShowTitle)
	ds.Projector_UsedAsDefaultProjectorForAgendaItemListInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForAgendaItemListInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForAmendmentInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForAmendmentInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForAssignmentInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForAssignmentInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForAssignmentPollInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForAssignmentPollInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForCountdownInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForCountdownInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForCurrentLosInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForCurrentLosInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForListOfSpeakersInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForListOfSpeakersInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForMediafileInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForMediafileInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForMessageInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForMessageInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForMotionBlockInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForMotionBlockInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForMotionInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForMotionInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForMotionPollInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForMotionPollInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForTopicInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForTopicInMeetingID)
	ds.Projector_UsedAsDefaultProjectorForTopicPollInMeetingID(id).Lazy(&c.UsedAsDefaultProjectorForTopicPollInMeetingID)
	ds.Projector_UsedAsReferenceProjectorMeetingID(id).Lazy(&c.UsedAsReferenceProjectorMeetingID)
	ds.Projector_Width(id).Lazy(&c.Width)
	return &c
}

func (b *projectorBuilder) Preload(rel builderWrapperI) *projectorBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *projectorBuilder) CurrentProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CurrentProjectionIDs",
			relField: "CurrentProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *projectorBuilder) HistoryProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "HistoryProjectionIDs",
			relField: "HistoryProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *projectorBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) PreviewProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PreviewProjectionIDs",
			relField: "PreviewProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForAgendaItemListInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForAgendaItemListInMeetingID",
			relField: "UsedAsDefaultProjectorForAgendaItemListInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForAmendmentInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForAmendmentInMeetingID",
			relField: "UsedAsDefaultProjectorForAmendmentInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForAssignmentInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForAssignmentInMeetingID",
			relField: "UsedAsDefaultProjectorForAssignmentInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForAssignmentPollInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForAssignmentPollInMeetingID",
			relField: "UsedAsDefaultProjectorForAssignmentPollInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForCountdownInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForCountdownInMeetingID",
			relField: "UsedAsDefaultProjectorForCountdownInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForCurrentLosInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForCurrentLosInMeetingID",
			relField: "UsedAsDefaultProjectorForCurrentLosInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForListOfSpeakersInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForListOfSpeakersInMeetingID",
			relField: "UsedAsDefaultProjectorForListOfSpeakersInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForMediafileInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForMediafileInMeetingID",
			relField: "UsedAsDefaultProjectorForMediafileInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForMessageInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForMessageInMeetingID",
			relField: "UsedAsDefaultProjectorForMessageInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForMotionBlockInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForMotionBlockInMeetingID",
			relField: "UsedAsDefaultProjectorForMotionBlockInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForMotionInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForMotionInMeetingID",
			relField: "UsedAsDefaultProjectorForMotionInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForMotionPollInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForMotionPollInMeetingID",
			relField: "UsedAsDefaultProjectorForMotionPollInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForTopicInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForTopicInMeetingID",
			relField: "UsedAsDefaultProjectorForTopicInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsDefaultProjectorForTopicPollInMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsDefaultProjectorForTopicPollInMeetingID",
			relField: "UsedAsDefaultProjectorForTopicPollInMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorBuilder) UsedAsReferenceProjectorMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsReferenceProjectorMeetingID",
			relField: "UsedAsReferenceProjectorMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (r *Fetch) Projector(ids ...int) *projectorBuilder {
	return &projectorBuilder{
		builder: builder[projectorBuilder, *projectorBuilder, Projector, *Projector]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Projector) Projector { return *p },
		},
	}
}

// ProjectorCountdown has all fields from projector_countdown.
type ProjectorCountdown struct {
	CountdownTime                          float64
	DefaultTime                            int
	Description                            string
	ID                                     int
	MeetingID                              int
	ProjectionIDs                          []int
	Running                                bool
	Title                                  string
	UsedAsListOfSpeakersCountdownMeetingID dsfetch.Maybe[int]
	UsedAsPollCountdownMeetingID           dsfetch.Maybe[int]
	Meeting                                *Meeting
	ProjectionList                         []Projection
	UsedAsListOfSpeakersCountdownMeeting   *dsfetch.Maybe[Meeting]
	UsedAsPollCountdownMeeting             *dsfetch.Maybe[Meeting]
}

type projectorCountdownBuilder struct {
	builder[projectorCountdownBuilder, *projectorCountdownBuilder, ProjectorCountdown, *ProjectorCountdown]
}

func (b *projectorCountdownBuilder) lazy(ds *Fetch, idI any) *ProjectorCountdown {
	id := idI.(int)
	c := ProjectorCountdown{}
	ds.ProjectorCountdown_CountdownTime(id).Lazy(&c.CountdownTime)
	ds.ProjectorCountdown_DefaultTime(id).Lazy(&c.DefaultTime)
	ds.ProjectorCountdown_Description(id).Lazy(&c.Description)
	ds.ProjectorCountdown_ID(id).Lazy(&c.ID)
	ds.ProjectorCountdown_MeetingID(id).Lazy(&c.MeetingID)
	ds.ProjectorCountdown_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.ProjectorCountdown_Running(id).Lazy(&c.Running)
	ds.ProjectorCountdown_Title(id).Lazy(&c.Title)
	ds.ProjectorCountdown_UsedAsListOfSpeakersCountdownMeetingID(id).Lazy(&c.UsedAsListOfSpeakersCountdownMeetingID)
	ds.ProjectorCountdown_UsedAsPollCountdownMeetingID(id).Lazy(&c.UsedAsPollCountdownMeetingID)
	return &c
}

func (b *projectorCountdownBuilder) Preload(rel builderWrapperI) *projectorCountdownBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *projectorCountdownBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorCountdownBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (b *projectorCountdownBuilder) UsedAsListOfSpeakersCountdownMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsListOfSpeakersCountdownMeetingID",
			relField: "UsedAsListOfSpeakersCountdownMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorCountdownBuilder) UsedAsPollCountdownMeeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "UsedAsPollCountdownMeetingID",
			relField: "UsedAsPollCountdownMeeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (r *Fetch) ProjectorCountdown(ids ...int) *projectorCountdownBuilder {
	return &projectorCountdownBuilder{
		builder: builder[projectorCountdownBuilder, *projectorCountdownBuilder, ProjectorCountdown, *ProjectorCountdown]{
			ids:   ids,
			fetch: r,
			conv:  func(p *ProjectorCountdown) ProjectorCountdown { return *p },
		},
	}
}

// ProjectorMessage has all fields from projector_message.
type ProjectorMessage struct {
	ID             int
	MeetingID      int
	Message        string
	ProjectionIDs  []int
	Meeting        *Meeting
	ProjectionList []Projection
}

type projectorMessageBuilder struct {
	builder[projectorMessageBuilder, *projectorMessageBuilder, ProjectorMessage, *ProjectorMessage]
}

func (b *projectorMessageBuilder) lazy(ds *Fetch, idI any) *ProjectorMessage {
	id := idI.(int)
	c := ProjectorMessage{}
	ds.ProjectorMessage_ID(id).Lazy(&c.ID)
	ds.ProjectorMessage_MeetingID(id).Lazy(&c.MeetingID)
	ds.ProjectorMessage_Message(id).Lazy(&c.Message)
	ds.ProjectorMessage_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	return &c
}

func (b *projectorMessageBuilder) Preload(rel builderWrapperI) *projectorMessageBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *projectorMessageBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *projectorMessageBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (r *Fetch) ProjectorMessage(ids ...int) *projectorMessageBuilder {
	return &projectorMessageBuilder{
		builder: builder[projectorMessageBuilder, *projectorMessageBuilder, ProjectorMessage, *ProjectorMessage]{
			ids:   ids,
			fetch: r,
			conv:  func(p *ProjectorMessage) ProjectorMessage { return *p },
		},
	}
}

// Speaker has all fields from speaker.
type Speaker struct {
	Answer                         bool
	BeginTime                      int
	EndTime                        int
	ID                             int
	ListOfSpeakersID               int
	MeetingID                      int
	MeetingUserID                  dsfetch.Maybe[int]
	Note                           string
	PauseTime                      int
	PointOfOrder                   bool
	PointOfOrderCategoryID         dsfetch.Maybe[int]
	SpeechState                    dstypes.Speaker_SpeechState
	StructureLevelListOfSpeakersID dsfetch.Maybe[int]
	TotalPause                     int
	UnpauseTime                    int
	Weight                         int
	ListOfSpeakers                 *ListOfSpeakers
	Meeting                        *Meeting
	MeetingUser                    *dsfetch.Maybe[MeetingUser]
	PointOfOrderCategory           *dsfetch.Maybe[PointOfOrderCategory]
	StructureLevelListOfSpeakers   *dsfetch.Maybe[StructureLevelListOfSpeakers]
}

type speakerBuilder struct {
	builder[speakerBuilder, *speakerBuilder, Speaker, *Speaker]
}

func (b *speakerBuilder) lazy(ds *Fetch, idI any) *Speaker {
	id := idI.(int)
	c := Speaker{}
	ds.Speaker_Answer(id).Lazy(&c.Answer)
	ds.Speaker_BeginTime(id).Lazy(&c.BeginTime)
	ds.Speaker_EndTime(id).Lazy(&c.EndTime)
	ds.Speaker_ID(id).Lazy(&c.ID)
	ds.Speaker_ListOfSpeakersID(id).Lazy(&c.ListOfSpeakersID)
	ds.Speaker_MeetingID(id).Lazy(&c.MeetingID)
	ds.Speaker_MeetingUserID(id).Lazy(&c.MeetingUserID)
	ds.Speaker_Note(id).Lazy(&c.Note)
	ds.Speaker_PauseTime(id).Lazy(&c.PauseTime)
	ds.Speaker_PointOfOrder(id).Lazy(&c.PointOfOrder)
	ds.Speaker_PointOfOrderCategoryID(id).Lazy(&c.PointOfOrderCategoryID)
	ds.Speaker_SpeechState(id).Lazy(&c.SpeechState)
	ds.Speaker_StructureLevelListOfSpeakersID(id).Lazy(&c.StructureLevelListOfSpeakersID)
	ds.Speaker_TotalPause(id).Lazy(&c.TotalPause)
	ds.Speaker_UnpauseTime(id).Lazy(&c.UnpauseTime)
	ds.Speaker_Weight(id).Lazy(&c.Weight)
	return &c
}

func (b *speakerBuilder) Preload(rel builderWrapperI) *speakerBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *speakerBuilder) ListOfSpeakers() *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersID",
			relField: "ListOfSpeakers",
			conv:     func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

func (b *speakerBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *speakerBuilder) MeetingUser() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserID",
			relField: "MeetingUser",
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *speakerBuilder) PointOfOrderCategory() *pointOfOrderCategoryBuilder {
	return &pointOfOrderCategoryBuilder{
		builder: builder[pointOfOrderCategoryBuilder, *pointOfOrderCategoryBuilder, PointOfOrderCategory, *PointOfOrderCategory]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PointOfOrderCategoryID",
			relField: "PointOfOrderCategory",
			conv:     func(p *PointOfOrderCategory) PointOfOrderCategory { return *p },
		},
	}
}

func (b *speakerBuilder) StructureLevelListOfSpeakers() *structureLevelListOfSpeakersBuilder {
	return &structureLevelListOfSpeakersBuilder{
		builder: builder[structureLevelListOfSpeakersBuilder, *structureLevelListOfSpeakersBuilder, StructureLevelListOfSpeakers, *StructureLevelListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StructureLevelListOfSpeakersID",
			relField: "StructureLevelListOfSpeakers",
			conv:     func(p *StructureLevelListOfSpeakers) StructureLevelListOfSpeakers { return *p },
		},
	}
}

func (r *Fetch) Speaker(ids ...int) *speakerBuilder {
	return &speakerBuilder{
		builder: builder[speakerBuilder, *speakerBuilder, Speaker, *Speaker]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Speaker) Speaker { return *p },
		},
	}
}

// StructureLevel has all fields from structure_level.
type StructureLevel struct {
	Color                            string
	DefaultTime                      int
	ID                               int
	MeetingID                        int
	MeetingUserIDs                   []int
	Name                             string
	StructureLevelListOfSpeakersIDs  []int
	Meeting                          *Meeting
	MeetingUserList                  []MeetingUser
	StructureLevelListOfSpeakersList []StructureLevelListOfSpeakers
}

type structureLevelBuilder struct {
	builder[structureLevelBuilder, *structureLevelBuilder, StructureLevel, *StructureLevel]
}

func (b *structureLevelBuilder) lazy(ds *Fetch, idI any) *StructureLevel {
	id := idI.(int)
	c := StructureLevel{}
	ds.StructureLevel_Color(id).Lazy(&c.Color)
	ds.StructureLevel_DefaultTime(id).Lazy(&c.DefaultTime)
	ds.StructureLevel_ID(id).Lazy(&c.ID)
	ds.StructureLevel_MeetingID(id).Lazy(&c.MeetingID)
	ds.StructureLevel_MeetingUserIDs(id).Lazy(&c.MeetingUserIDs)
	ds.StructureLevel_Name(id).Lazy(&c.Name)
	ds.StructureLevel_StructureLevelListOfSpeakersIDs(id).Lazy(&c.StructureLevelListOfSpeakersIDs)
	return &c
}

func (b *structureLevelBuilder) Preload(rel builderWrapperI) *structureLevelBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *structureLevelBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *structureLevelBuilder) MeetingUserList() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserIDs",
			relField: "MeetingUserList",
			many:     true,
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *structureLevelBuilder) StructureLevelListOfSpeakersList() *structureLevelListOfSpeakersBuilder {
	return &structureLevelListOfSpeakersBuilder{
		builder: builder[structureLevelListOfSpeakersBuilder, *structureLevelListOfSpeakersBuilder, StructureLevelListOfSpeakers, *StructureLevelListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StructureLevelListOfSpeakersIDs",
			relField: "StructureLevelListOfSpeakersList",
			many:     true,
			conv:     func(p *StructureLevelListOfSpeakers) StructureLevelListOfSpeakers { return *p },
		},
	}
}

func (r *Fetch) StructureLevel(ids ...int) *structureLevelBuilder {
	return &structureLevelBuilder{
		builder: builder[structureLevelBuilder, *structureLevelBuilder, StructureLevel, *StructureLevel]{
			ids:   ids,
			fetch: r,
			conv:  func(p *StructureLevel) StructureLevel { return *p },
		},
	}
}

// StructureLevelListOfSpeakers has all fields from structure_level_list_of_speakers.
type StructureLevelListOfSpeakers struct {
	AdditionalTime   float64
	CurrentStartTime int
	ID               int
	InitialTime      int
	ListOfSpeakersID int
	MeetingID        int
	RemainingTime    float64
	SpeakerIDs       []int
	StructureLevelID int
	ListOfSpeakers   *ListOfSpeakers
	Meeting          *Meeting
	SpeakerList      []Speaker
	StructureLevel   *StructureLevel
}

type structureLevelListOfSpeakersBuilder struct {
	builder[structureLevelListOfSpeakersBuilder, *structureLevelListOfSpeakersBuilder, StructureLevelListOfSpeakers, *StructureLevelListOfSpeakers]
}

func (b *structureLevelListOfSpeakersBuilder) lazy(ds *Fetch, idI any) *StructureLevelListOfSpeakers {
	id := idI.(int)
	c := StructureLevelListOfSpeakers{}
	ds.StructureLevelListOfSpeakers_AdditionalTime(id).Lazy(&c.AdditionalTime)
	ds.StructureLevelListOfSpeakers_CurrentStartTime(id).Lazy(&c.CurrentStartTime)
	ds.StructureLevelListOfSpeakers_ID(id).Lazy(&c.ID)
	ds.StructureLevelListOfSpeakers_InitialTime(id).Lazy(&c.InitialTime)
	ds.StructureLevelListOfSpeakers_ListOfSpeakersID(id).Lazy(&c.ListOfSpeakersID)
	ds.StructureLevelListOfSpeakers_MeetingID(id).Lazy(&c.MeetingID)
	ds.StructureLevelListOfSpeakers_RemainingTime(id).Lazy(&c.RemainingTime)
	ds.StructureLevelListOfSpeakers_SpeakerIDs(id).Lazy(&c.SpeakerIDs)
	ds.StructureLevelListOfSpeakers_StructureLevelID(id).Lazy(&c.StructureLevelID)
	return &c
}

func (b *structureLevelListOfSpeakersBuilder) Preload(rel builderWrapperI) *structureLevelListOfSpeakersBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *structureLevelListOfSpeakersBuilder) ListOfSpeakers() *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersID",
			relField: "ListOfSpeakers",
			conv:     func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

func (b *structureLevelListOfSpeakersBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *structureLevelListOfSpeakersBuilder) SpeakerList() *speakerBuilder {
	return &speakerBuilder{
		builder: builder[speakerBuilder, *speakerBuilder, Speaker, *Speaker]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "SpeakerIDs",
			relField: "SpeakerList",
			many:     true,
			conv:     func(p *Speaker) Speaker { return *p },
		},
	}
}

func (b *structureLevelListOfSpeakersBuilder) StructureLevel() *structureLevelBuilder {
	return &structureLevelBuilder{
		builder: builder[structureLevelBuilder, *structureLevelBuilder, StructureLevel, *StructureLevel]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "StructureLevelID",
			relField: "StructureLevel",
			conv:     func(p *StructureLevel) StructureLevel { return *p },
		},
	}
}

func (r *Fetch) StructureLevelListOfSpeakers(ids ...int) *structureLevelListOfSpeakersBuilder {
	return &structureLevelListOfSpeakersBuilder{
		builder: builder[structureLevelListOfSpeakersBuilder, *structureLevelListOfSpeakersBuilder, StructureLevelListOfSpeakers, *StructureLevelListOfSpeakers]{
			ids:   ids,
			fetch: r,
			conv:  func(p *StructureLevelListOfSpeakers) StructureLevelListOfSpeakers { return *p },
		},
	}
}

// Tag has all fields from tag.
type Tag struct {
	ID        int
	MeetingID int
	Name      string
	TaggedIDs []string
	Meeting   *Meeting
}

type tagBuilder struct {
	builder[tagBuilder, *tagBuilder, Tag, *Tag]
}

func (b *tagBuilder) lazy(ds *Fetch, idI any) *Tag {
	id := idI.(int)
	c := Tag{}
	ds.Tag_ID(id).Lazy(&c.ID)
	ds.Tag_MeetingID(id).Lazy(&c.MeetingID)
	ds.Tag_Name(id).Lazy(&c.Name)
	ds.Tag_TaggedIDs(id).Lazy(&c.TaggedIDs)
	return &c
}

func (b *tagBuilder) Preload(rel builderWrapperI) *tagBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *tagBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (r *Fetch) Tag(ids ...int) *tagBuilder {
	return &tagBuilder{
		builder: builder[tagBuilder, *tagBuilder, Tag, *Tag]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Tag) Tag { return *p },
		},
	}
}

// Theme has all fields from theme.
type Theme struct {
	Abstain                string
	Accent100              string
	Accent200              string
	Accent300              string
	Accent400              string
	Accent50               string
	Accent500              string
	Accent600              string
	Accent700              string
	Accent800              string
	Accent900              string
	AccentA100             string
	AccentA200             string
	AccentA400             string
	AccentA700             string
	Headbar                string
	ID                     int
	Name                   string
	No                     string
	OrganizationID         int
	Primary100             string
	Primary200             string
	Primary300             string
	Primary400             string
	Primary50              string
	Primary500             string
	Primary600             string
	Primary700             string
	Primary800             string
	Primary900             string
	PrimaryA100            string
	PrimaryA200            string
	PrimaryA400            string
	PrimaryA700            string
	ThemeForOrganizationID dsfetch.Maybe[int]
	Warn100                string
	Warn200                string
	Warn300                string
	Warn400                string
	Warn50                 string
	Warn500                string
	Warn600                string
	Warn700                string
	Warn800                string
	Warn900                string
	WarnA100               string
	WarnA200               string
	WarnA400               string
	WarnA700               string
	Yes                    string
	Organization           *Organization
	ThemeForOrganization   *dsfetch.Maybe[Organization]
}

type themeBuilder struct {
	builder[themeBuilder, *themeBuilder, Theme, *Theme]
}

func (b *themeBuilder) lazy(ds *Fetch, idI any) *Theme {
	id := idI.(int)
	c := Theme{}
	ds.Theme_Abstain(id).Lazy(&c.Abstain)
	ds.Theme_Accent100(id).Lazy(&c.Accent100)
	ds.Theme_Accent200(id).Lazy(&c.Accent200)
	ds.Theme_Accent300(id).Lazy(&c.Accent300)
	ds.Theme_Accent400(id).Lazy(&c.Accent400)
	ds.Theme_Accent50(id).Lazy(&c.Accent50)
	ds.Theme_Accent500(id).Lazy(&c.Accent500)
	ds.Theme_Accent600(id).Lazy(&c.Accent600)
	ds.Theme_Accent700(id).Lazy(&c.Accent700)
	ds.Theme_Accent800(id).Lazy(&c.Accent800)
	ds.Theme_Accent900(id).Lazy(&c.Accent900)
	ds.Theme_AccentA100(id).Lazy(&c.AccentA100)
	ds.Theme_AccentA200(id).Lazy(&c.AccentA200)
	ds.Theme_AccentA400(id).Lazy(&c.AccentA400)
	ds.Theme_AccentA700(id).Lazy(&c.AccentA700)
	ds.Theme_Headbar(id).Lazy(&c.Headbar)
	ds.Theme_ID(id).Lazy(&c.ID)
	ds.Theme_Name(id).Lazy(&c.Name)
	ds.Theme_No(id).Lazy(&c.No)
	ds.Theme_OrganizationID(id).Lazy(&c.OrganizationID)
	ds.Theme_Primary100(id).Lazy(&c.Primary100)
	ds.Theme_Primary200(id).Lazy(&c.Primary200)
	ds.Theme_Primary300(id).Lazy(&c.Primary300)
	ds.Theme_Primary400(id).Lazy(&c.Primary400)
	ds.Theme_Primary50(id).Lazy(&c.Primary50)
	ds.Theme_Primary500(id).Lazy(&c.Primary500)
	ds.Theme_Primary600(id).Lazy(&c.Primary600)
	ds.Theme_Primary700(id).Lazy(&c.Primary700)
	ds.Theme_Primary800(id).Lazy(&c.Primary800)
	ds.Theme_Primary900(id).Lazy(&c.Primary900)
	ds.Theme_PrimaryA100(id).Lazy(&c.PrimaryA100)
	ds.Theme_PrimaryA200(id).Lazy(&c.PrimaryA200)
	ds.Theme_PrimaryA400(id).Lazy(&c.PrimaryA400)
	ds.Theme_PrimaryA700(id).Lazy(&c.PrimaryA700)
	ds.Theme_ThemeForOrganizationID(id).Lazy(&c.ThemeForOrganizationID)
	ds.Theme_Warn100(id).Lazy(&c.Warn100)
	ds.Theme_Warn200(id).Lazy(&c.Warn200)
	ds.Theme_Warn300(id).Lazy(&c.Warn300)
	ds.Theme_Warn400(id).Lazy(&c.Warn400)
	ds.Theme_Warn50(id).Lazy(&c.Warn50)
	ds.Theme_Warn500(id).Lazy(&c.Warn500)
	ds.Theme_Warn600(id).Lazy(&c.Warn600)
	ds.Theme_Warn700(id).Lazy(&c.Warn700)
	ds.Theme_Warn800(id).Lazy(&c.Warn800)
	ds.Theme_Warn900(id).Lazy(&c.Warn900)
	ds.Theme_WarnA100(id).Lazy(&c.WarnA100)
	ds.Theme_WarnA200(id).Lazy(&c.WarnA200)
	ds.Theme_WarnA400(id).Lazy(&c.WarnA400)
	ds.Theme_WarnA700(id).Lazy(&c.WarnA700)
	ds.Theme_Yes(id).Lazy(&c.Yes)
	return &c
}

func (b *themeBuilder) Preload(rel builderWrapperI) *themeBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *themeBuilder) Organization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationID",
			relField: "Organization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (b *themeBuilder) ThemeForOrganization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ThemeForOrganizationID",
			relField: "ThemeForOrganization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (r *Fetch) Theme(ids ...int) *themeBuilder {
	return &themeBuilder{
		builder: builder[themeBuilder, *themeBuilder, Theme, *Theme]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Theme) Theme { return *p },
		},
	}
}

// Topic has all fields from topic.
type Topic struct {
	AgendaItemID                   int
	AttachmentMeetingMediafileIDs  []int
	HistoryEntryIDs                []int
	ID                             int
	ListOfSpeakersID               int
	MeetingID                      int
	PollIDs                        []int
	ProjectionIDs                  []int
	SequentialNumber               int
	Text                           string
	Title                          string
	AgendaItem                     *AgendaItem
	AttachmentMeetingMediafileList []MeetingMediafile
	HistoryEntryList               []HistoryEntry
	ListOfSpeakers                 *ListOfSpeakers
	Meeting                        *Meeting
	PollList                       []Poll
	ProjectionList                 []Projection
}

type topicBuilder struct {
	builder[topicBuilder, *topicBuilder, Topic, *Topic]
}

func (b *topicBuilder) lazy(ds *Fetch, idI any) *Topic {
	id := idI.(int)
	c := Topic{}
	ds.Topic_AgendaItemID(id).Lazy(&c.AgendaItemID)
	ds.Topic_AttachmentMeetingMediafileIDs(id).Lazy(&c.AttachmentMeetingMediafileIDs)
	ds.Topic_HistoryEntryIDs(id).Lazy(&c.HistoryEntryIDs)
	ds.Topic_ID(id).Lazy(&c.ID)
	ds.Topic_ListOfSpeakersID(id).Lazy(&c.ListOfSpeakersID)
	ds.Topic_MeetingID(id).Lazy(&c.MeetingID)
	ds.Topic_PollIDs(id).Lazy(&c.PollIDs)
	ds.Topic_ProjectionIDs(id).Lazy(&c.ProjectionIDs)
	ds.Topic_SequentialNumber(id).Lazy(&c.SequentialNumber)
	ds.Topic_Text(id).Lazy(&c.Text)
	ds.Topic_Title(id).Lazy(&c.Title)
	return &c
}

func (b *topicBuilder) Preload(rel builderWrapperI) *topicBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *topicBuilder) AgendaItem() *agendaItemBuilder {
	return &agendaItemBuilder{
		builder: builder[agendaItemBuilder, *agendaItemBuilder, AgendaItem, *AgendaItem]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AgendaItemID",
			relField: "AgendaItem",
			conv:     func(p *AgendaItem) AgendaItem { return *p },
		},
	}
}

func (b *topicBuilder) AttachmentMeetingMediafileList() *meetingMediafileBuilder {
	return &meetingMediafileBuilder{
		builder: builder[meetingMediafileBuilder, *meetingMediafileBuilder, MeetingMediafile, *MeetingMediafile]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "AttachmentMeetingMediafileIDs",
			relField: "AttachmentMeetingMediafileList",
			many:     true,
			conv:     func(p *MeetingMediafile) MeetingMediafile { return *p },
		},
	}
}

func (b *topicBuilder) HistoryEntryList() *historyEntryBuilder {
	return &historyEntryBuilder{
		builder: builder[historyEntryBuilder, *historyEntryBuilder, HistoryEntry, *HistoryEntry]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "HistoryEntryIDs",
			relField: "HistoryEntryList",
			many:     true,
			conv:     func(p *HistoryEntry) HistoryEntry { return *p },
		},
	}
}

func (b *topicBuilder) ListOfSpeakers() *listOfSpeakersBuilder {
	return &listOfSpeakersBuilder{
		builder: builder[listOfSpeakersBuilder, *listOfSpeakersBuilder, ListOfSpeakers, *ListOfSpeakers]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ListOfSpeakersID",
			relField: "ListOfSpeakers",
			conv:     func(p *ListOfSpeakers) ListOfSpeakers { return *p },
		},
	}
}

func (b *topicBuilder) Meeting() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingID",
			relField: "Meeting",
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *topicBuilder) PollList() *pollBuilder {
	return &pollBuilder{
		builder: builder[pollBuilder, *pollBuilder, Poll, *Poll]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollIDs",
			relField: "PollList",
			many:     true,
			conv:     func(p *Poll) Poll { return *p },
		},
	}
}

func (b *topicBuilder) ProjectionList() *projectionBuilder {
	return &projectionBuilder{
		builder: builder[projectionBuilder, *projectionBuilder, Projection, *Projection]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "ProjectionIDs",
			relField: "ProjectionList",
			many:     true,
			conv:     func(p *Projection) Projection { return *p },
		},
	}
}

func (r *Fetch) Topic(ids ...int) *topicBuilder {
	return &topicBuilder{
		builder: builder[topicBuilder, *topicBuilder, Topic, *Topic]{
			ids:   ids,
			fetch: r,
			conv:  func(p *Topic) Topic { return *p },
		},
	}
}

// User has all fields from user.
type User struct {
	CanChangeOwnPassword        bool
	CommitteeIDs                []int
	CommitteeManagementIDs      []int
	DefaultPassword             string
	DefaultVoteWeight           decimal.Decimal
	Email                       string
	External                    bool
	FirstName                   string
	GenderID                    dsfetch.Maybe[int]
	HistoryEntryIDs             []int
	HistoryPositionIDs          []int
	HomeCommitteeID             dsfetch.Maybe[int]
	ID                          int
	IsActive                    bool
	IsDemoUser                  bool
	IsPhysicalPerson            bool
	IsPresentInMeetingIDs       []int
	LastEmailSent               int
	LastLogin                   int
	LastName                    string
	MeetingIDs                  []int
	MeetingUserIDs              []int
	MemberNumber                string
	OrganizationID              int
	OrganizationManagementLevel dstypes.User_OrganizationManagementLevel
	Password                    string
	PollOptionIDs               []int
	Pronoun                     string
	SamlID                      string
	Title                       string
	Username                    string
	CommitteeList               []Committee
	CommitteeManagementList     []Committee
	Gender                      *dsfetch.Maybe[Gender]
	HistoryEntryList            []HistoryEntry
	HistoryPositionList         []HistoryPosition
	HomeCommittee               *dsfetch.Maybe[Committee]
	IsPresentInMeetingList      []Meeting
	MeetingList                 []Meeting
	MeetingUserList             []MeetingUser
	Organization                *Organization
	PollOptionList              []PollOption
}

type userBuilder struct {
	builder[userBuilder, *userBuilder, User, *User]
}

func (b *userBuilder) lazy(ds *Fetch, idI any) *User {
	id := idI.(int)
	c := User{}
	ds.User_CanChangeOwnPassword(id).Lazy(&c.CanChangeOwnPassword)
	ds.User_CommitteeIDs(id).Lazy(&c.CommitteeIDs)
	ds.User_CommitteeManagementIDs(id).Lazy(&c.CommitteeManagementIDs)
	ds.User_DefaultPassword(id).Lazy(&c.DefaultPassword)
	ds.User_DefaultVoteWeight(id).Lazy(&c.DefaultVoteWeight)
	ds.User_Email(id).Lazy(&c.Email)
	ds.User_External(id).Lazy(&c.External)
	ds.User_FirstName(id).Lazy(&c.FirstName)
	ds.User_GenderID(id).Lazy(&c.GenderID)
	ds.User_HistoryEntryIDs(id).Lazy(&c.HistoryEntryIDs)
	ds.User_HistoryPositionIDs(id).Lazy(&c.HistoryPositionIDs)
	ds.User_HomeCommitteeID(id).Lazy(&c.HomeCommitteeID)
	ds.User_ID(id).Lazy(&c.ID)
	ds.User_IsActive(id).Lazy(&c.IsActive)
	ds.User_IsDemoUser(id).Lazy(&c.IsDemoUser)
	ds.User_IsPhysicalPerson(id).Lazy(&c.IsPhysicalPerson)
	ds.User_IsPresentInMeetingIDs(id).Lazy(&c.IsPresentInMeetingIDs)
	ds.User_LastEmailSent(id).Lazy(&c.LastEmailSent)
	ds.User_LastLogin(id).Lazy(&c.LastLogin)
	ds.User_LastName(id).Lazy(&c.LastName)
	ds.User_MeetingIDs(id).Lazy(&c.MeetingIDs)
	ds.User_MeetingUserIDs(id).Lazy(&c.MeetingUserIDs)
	ds.User_MemberNumber(id).Lazy(&c.MemberNumber)
	ds.User_OrganizationID(id).Lazy(&c.OrganizationID)
	ds.User_OrganizationManagementLevel(id).Lazy(&c.OrganizationManagementLevel)
	ds.User_Password(id).Lazy(&c.Password)
	ds.User_PollOptionIDs(id).Lazy(&c.PollOptionIDs)
	ds.User_Pronoun(id).Lazy(&c.Pronoun)
	ds.User_SamlID(id).Lazy(&c.SamlID)
	ds.User_Title(id).Lazy(&c.Title)
	ds.User_Username(id).Lazy(&c.Username)
	return &c
}

func (b *userBuilder) Preload(rel builderWrapperI) *userBuilder {
	b.builder.Preload(rel)
	return b
}

func (b *userBuilder) CommitteeList() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CommitteeIDs",
			relField: "CommitteeList",
			many:     true,
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *userBuilder) CommitteeManagementList() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "CommitteeManagementIDs",
			relField: "CommitteeManagementList",
			many:     true,
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *userBuilder) Gender() *genderBuilder {
	return &genderBuilder{
		builder: builder[genderBuilder, *genderBuilder, Gender, *Gender]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "GenderID",
			relField: "Gender",
			conv:     func(p *Gender) Gender { return *p },
		},
	}
}

func (b *userBuilder) HistoryEntryList() *historyEntryBuilder {
	return &historyEntryBuilder{
		builder: builder[historyEntryBuilder, *historyEntryBuilder, HistoryEntry, *HistoryEntry]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "HistoryEntryIDs",
			relField: "HistoryEntryList",
			many:     true,
			conv:     func(p *HistoryEntry) HistoryEntry { return *p },
		},
	}
}

func (b *userBuilder) HistoryPositionList() *historyPositionBuilder {
	return &historyPositionBuilder{
		builder: builder[historyPositionBuilder, *historyPositionBuilder, HistoryPosition, *HistoryPosition]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "HistoryPositionIDs",
			relField: "HistoryPositionList",
			many:     true,
			conv:     func(p *HistoryPosition) HistoryPosition { return *p },
		},
	}
}

func (b *userBuilder) HomeCommittee() *committeeBuilder {
	return &committeeBuilder{
		builder: builder[committeeBuilder, *committeeBuilder, Committee, *Committee]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "HomeCommitteeID",
			relField: "HomeCommittee",
			conv:     func(p *Committee) Committee { return *p },
		},
	}
}

func (b *userBuilder) IsPresentInMeetingList() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "IsPresentInMeetingIDs",
			relField: "IsPresentInMeetingList",
			many:     true,
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *userBuilder) MeetingList() *meetingBuilder {
	return &meetingBuilder{
		builder: builder[meetingBuilder, *meetingBuilder, Meeting, *Meeting]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingIDs",
			relField: "MeetingList",
			many:     true,
			conv:     func(p *Meeting) Meeting { return *p },
		},
	}
}

func (b *userBuilder) MeetingUserList() *meetingUserBuilder {
	return &meetingUserBuilder{
		builder: builder[meetingUserBuilder, *meetingUserBuilder, MeetingUser, *MeetingUser]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "MeetingUserIDs",
			relField: "MeetingUserList",
			many:     true,
			conv:     func(p *MeetingUser) MeetingUser { return *p },
		},
	}
}

func (b *userBuilder) Organization() *organizationBuilder {
	return &organizationBuilder{
		builder: builder[organizationBuilder, *organizationBuilder, Organization, *Organization]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "OrganizationID",
			relField: "Organization",
			conv:     func(p *Organization) Organization { return *p },
		},
	}
}

func (b *userBuilder) PollOptionList() *pollOptionBuilder {
	return &pollOptionBuilder{
		builder: builder[pollOptionBuilder, *pollOptionBuilder, PollOption, *PollOption]{
			fetch:    b.fetch,
			parent:   b,
			idField:  "PollOptionIDs",
			relField: "PollOptionList",
			many:     true,
			conv:     func(p *PollOption) PollOption { return *p },
		},
	}
}

func (r *Fetch) User(ids ...int) *userBuilder {
	return &userBuilder{
		builder: builder[userBuilder, *userBuilder, User, *User]{
			ids:   ids,
			fetch: r,
			conv:  func(p *User) User { return *p },
		},
	}
}
