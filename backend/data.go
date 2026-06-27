package main

// ---------------------------------------------------------------------------
// PORTFOLIO CONTENT
// ---------------------------------------------------------------------------
// Edit the values below to personalise your portfolio. This is the single
// source of truth for every page. Restart the server after changes.
// ---------------------------------------------------------------------------

var profile = Profile{
	Name:        "Your Name",
	Title:       "Full-Stack Developer",
	Description: "I build clean, performant web applications from front-end to back-end. Passionate about elegant code, great UX, and continuous learning.",
	CVURL:       "/api/cv", // served by the backend (see static/cv.pdf)
}

var about = About{
	PhotoURL: "/images/profile.jpg", // place your photo at frontend/public/images/profile.jpg
	Bio:      "Hi! I'm a developer who loves turning ideas into real products. I enjoy working across the stack, solving hard problems, and shipping software that people actually use. When I'm not coding, you'll find me exploring new technologies and contributing to open source.",
	Details: []AboutField{
		{Label: "Full Name", Value: "Your Full Name"},
		{Label: "Location", Value: "Your City, Country"},
		{Label: "Email", Value: "you@example.com"},
		{Label: "Languages", Value: "English, Thai"},
		{Label: "Availability", Value: "Open to opportunities"},
	},
}

var skillGroups = []SkillGroup{
	{
		Category: "Frontend",
		Skills: []Skill{
			{Name: "HTML", Level: 95},
			{Name: "CSS", Level: 90},
			{Name: "JavaScript", Level: 90},
			{Name: "TypeScript", Level: 85},
			{Name: "Vue", Level: 85},
		},
	},
	{
		Category: "Backend",
		Skills: []Skill{
			{Name: "Go", Level: 80},
			{Name: "Python", Level: 85},
			{Name: "Node.js", Level: 75},
			{Name: "SQL", Level: 80},
		},
	},
	{
		Category: "Tools & DevOps",
		Skills: []Skill{
			{Name: "Git", Level: 90},
			{Name: "Docker", Level: 70},
			{Name: "Linux", Level: 75},
		},
	},
}

var projects = []Project{
	{
		Title:       "Portfolio Website",
		Description: "A full-stack personal portfolio built with a Vue 3 SPA frontend and a Go REST API backend.",
		Tech:        []string{"Vue", "TypeScript", "Go"},
		GithubURL:   "https://github.com/yourusername/portfolio",
		DemoURL:     "",
		ImageURL:    "/images/projects/portfolio.jpg",
	},
	{
		Title:       "Task Manager App",
		Description: "A productivity app with authentication, real-time updates, and a clean dashboard.",
		Tech:        []string{"Python", "FastAPI", "React"},
		GithubURL:   "https://github.com/yourusername/task-manager",
		DemoURL:     "",
		ImageURL:    "/images/projects/tasks.jpg",
	},
	{
		Title:       "Weather Dashboard",
		Description: "A responsive dashboard that visualises weather data from a public API.",
		Tech:        []string{"JavaScript", "CSS", "Charts"},
		GithubURL:   "https://github.com/yourusername/weather-dashboard",
		DemoURL:     "",
		ImageURL:    "/images/projects/weather.jpg",
	},
}

var certificates = []Certificate{
	{
		Title:    "Example Certification 1",
		Issuer:   "Issuing Organisation",
		Date:     "2024",
		URL:      "https://example.com/credential/1",
		ImageURL: "/images/certificates/cert1.jpg",
	},
	{
		Title:    "Example Certification 2",
		Issuer:   "Issuing Organisation",
		Date:     "2023",
		URL:      "https://example.com/credential/2",
		ImageURL: "/images/certificates/cert2.jpg",
	},
}

var contact = Contact{
	Email:    "you@example.com",
	Phone:    "+00 000 000 0000",
	Location: "Your City, Country",
	Socials: []SocialLink{
		{Platform: "GitHub", URL: "https://github.com/yourusername", Handle: "@yourusername"},
		{Platform: "LinkedIn", URL: "https://linkedin.com/in/yourusername", Handle: "in/yourusername"},
		{Platform: "Twitter", URL: "https://twitter.com/yourusername", Handle: "@yourusername"},
	},
}
