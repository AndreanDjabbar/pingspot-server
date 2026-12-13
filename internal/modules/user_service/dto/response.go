package dto

type SaveUserProfileResponse struct {
	UserID          uint    `json:"userID"`
	FullName        string  `json:"fullName"`
	Bio             *string `json:"bio"`
	ProfilePicture  *string `json:"profilePicture"`
	Username		string  `json:"username"`
	Gender 	   		*string `json:"gender"`
	Birthday   		*string `json:"birthday"`
}

type GetProfileResponse struct {
	UserID          uint    `json:"userID"`
	FullName        string  `json:"fullName"`
	Bio             *string `json:"bio"`
	ProfilePicture  *string `json:"profilePicture"`
	Username		string  `json:"username"`
	Birthday   		*string `json:"birthday"`
	Gender 	   		*string `json:"gender"`
	Email			string  `json:"email"`	
	IsDefaultUsername bool    `json:"isDefaultUsername"`
	IsDisableEmailNotification bool    `json:"isDisableEmailNotification"`
	IsCompleteProfile bool    `json:"isCompleteProfile"`
	MissingFields 	[]string `json:"missingFields,omitempty"`
}

type GetUserStatisticsResponse struct {
	TotalUsers         int64            `json:"totalUsers"`
	UsersByGender      map[string]int64 `json:"usersByGender"`
	MonthlyUserCounts  map[string]int64 `json:"monthlyUserCounts"`
}

type SearchResponse struct {
	UsersData []SearchUsers `json:"usersData"`
}

type CreateUserResponse struct {
    ID                         uint    `json:"id"`
    Username                   string  `json:"username"`
    Email                      string  `json:"email"`
    FullName                   string  `json:"fullName"`
    Provider                   string  `json:"provider"`
    IsVerified                 bool    `json:"isVerified"`
    ProviderID                 *string `json:"providerId,omitempty"`
    IsDisableEmailNotification bool    `json:"isDisableEmailNotification"`
}