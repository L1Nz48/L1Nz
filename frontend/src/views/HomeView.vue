<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { api } from '@/services/api'
import { useFetch } from '@/composables/useFetch'
import type { Profile } from '@/types'

const { data: profile, error, loading } = useFetch<Profile>(api.profile)
</script>

<template>
  <section class="hero">
    <div v-if="loading" class="state">Loading…</div>
    <div v-else-if="error" class="state error">{{ error }}</div>
    <div v-else-if="profile" class="hero-inner">
      <p class="eyebrow">Welcome to my portfolio</p>
      <h1 class="name">{{ profile.name }}</h1>
      <h2 class="title">{{ profile.title }}</h2>
      <p class="desc">{{ profile.description }}</p>

      <div class="actions">
        <a class="btn btn-primary" :href="api.cvUrl" download>
          Download CV
        </a>
        <RouterLink class="btn btn-ghost" to="/projects">View Projects</RouterLink>
        <RouterLink class="btn btn-ghost" to="/contact">Get in Touch</RouterLink>
      </div>
    </div>
  </section>
</template>

<style scoped>
.hero {
  min-height: calc(100vh - 64px - 6.5rem);
  display: flex;
  align-items: center;
}

.hero-inner {
  max-width: 740px;
}

.name {
  font-size: clamp(2.4rem, 7vw, 4.2rem);
  line-height: 1.05;
  margin: 0 0 0.4rem;
  letter-spacing: -0.03em;
  background: linear-gradient(135deg, #fff, #aab4dd);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.title {
  font-size: clamp(1.2rem, 3vw, 1.7rem);
  font-weight: 600;
  margin: 0 0 1.25rem;
  color: var(--accent);
}

.desc {
  font-size: 1.1rem;
  color: var(--text-muted);
  margin: 0 0 2rem;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
}
</style>
