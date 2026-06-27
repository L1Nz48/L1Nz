// Type definitions mirroring the Go backend API responses.

export interface Profile {
  name: string
  title: string
  description: string
  cvUrl: string
}

export interface AboutField {
  label: string
  value: string
}

export interface About {
  photoUrl: string
  bio: string
  details: AboutField[]
}

export interface Skill {
  name: string
  level: number
}

export interface SkillGroup {
  category: string
  skills: Skill[]
}

export interface Project {
  title: string
  description: string
  tech: string[]
  githubUrl: string
  demoUrl: string
  imageUrl: string
}

export interface Certificate {
  title: string
  issuer: string
  date: string
  url: string
  imageUrl: string
}

export interface SocialLink {
  platform: string
  url: string
  handle: string
}

export interface Contact {
  email: string
  phone: string
  location: string
  socials: SocialLink[]
}
