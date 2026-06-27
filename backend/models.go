package main

// Profile holds the data shown on the Home page.
type Profile struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CVURL       string `json:"cvUrl"`
}

// About holds the data shown on the About page.
type About struct {
	PhotoURL string       `json:"photoUrl"`
	Bio      string       `json:"bio"`
	Details  []AboutField `json:"details"`
}

// AboutField is a single labelled piece of personal information.
type AboutField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// SkillGroup groups related skills under a category.
type SkillGroup struct {
	Category string  `json:"category"`
	Skills   []Skill `json:"skills"`
}

// Skill is a single capability with a proficiency level (0-100).
type Skill struct {
	Name  string `json:"name"`
	Level int    `json:"level"`
}

// Project showcases a single piece of work.
type Project struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tech        []string `json:"tech"`
	GithubURL   string   `json:"githubUrl"`
	DemoURL     string   `json:"demoUrl"`
	ImageURL    string   `json:"imageUrl"`
}

// Certificate represents an earned certification.
type Certificate struct {
	Title    string `json:"title"`
	Issuer   string `json:"issuer"`
	Date     string `json:"date"`
	URL      string `json:"url"`
	ImageURL string `json:"imageUrl"`
}

// SocialLink is a labelled link to a social/contact profile.
type SocialLink struct {
	Platform string `json:"platform"`
	URL      string `json:"url"`
	Handle   string `json:"handle"`
}

// Contact holds the data shown on the Contact page.
type Contact struct {
	Email    string       `json:"email"`
	Phone    string       `json:"phone"`
	Location string       `json:"location"`
	Socials  []SocialLink `json:"socials"`
}
