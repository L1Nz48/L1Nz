<script setup lang="ts">
import { api } from '@/services/api'
import { useFetch } from '@/composables/useFetch'
import type { Project } from '@/types'

const { data: projects, error, loading } = useFetch<Project[]>(api.projects)

function onImgError(e: Event) {
  const el = e.target as HTMLImageElement
  el.style.visibility = 'hidden'
}
</script>

<template>
  <div class="page-header">
    <p class="eyebrow">My work</p>
    <h1>Projects</h1>
    <p>A selection of things I've built. Each links to its GitHub repository.</p>
  </div>

  <div v-if="loading" class="state">Loading…</div>
  <div v-else-if="error" class="state error">{{ error }}</div>
  <div v-else-if="projects" class="grid grid-3">
    <article v-for="project in projects" :key="project.title" class="card project">
      <div class="thumb">
        <img :src="project.imageUrl" :alt="project.title" @error="onImgError" />
      </div>
      <div class="body">
        <h3>{{ project.title }}</h3>
        <p class="desc">{{ project.description }}</p>
        <ul class="tech">
          <li v-for="t in project.tech" :key="t">{{ t }}</li>
        </ul>
        <div class="links">
          <a
            v-if="project.githubUrl"
            class="btn btn-ghost sm"
            :href="project.githubUrl"
            target="_blank"
            rel="noopener"
          >
            GitHub
          </a>
          <a
            v-if="project.demoUrl"
            class="btn btn-primary sm"
            :href="project.demoUrl"
            target="_blank"
            rel="noopener"
          >
            Live Demo
          </a>
        </div>
      </div>
    </article>
  </div>
</template>

<style scoped>
.project {
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.thumb {
  aspect-ratio: 16 / 9;
  background: linear-gradient(135deg, var(--bg-elevated), var(--surface));
  display: grid;
  place-items: center;
}

.thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.body {
  padding: 1.25rem;
  display: flex;
  flex-direction: column;
  flex: 1;
}

.body h3 {
  margin: 0 0 0.5rem;
  font-size: 1.15rem;
}

.desc {
  color: var(--text-muted);
  margin: 0 0 1rem;
  font-size: 0.95rem;
}

.tech {
  list-style: none;
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  margin: 0 0 1.25rem;
  padding: 0;
}

.tech li {
  font-size: 0.78rem;
  padding: 0.25rem 0.6rem;
  border-radius: 999px;
  background: var(--bg-elevated);
  border: 1px solid var(--border);
  color: var(--text-muted);
}

.links {
  margin-top: auto;
  display: flex;
  gap: 0.6rem;
}

.btn.sm {
  padding: 0.45rem 0.9rem;
  font-size: 0.85rem;
}
</style>
