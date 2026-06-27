<script setup lang="ts">
import { api } from '@/services/api'
import { useFetch } from '@/composables/useFetch'
import type { About } from '@/types'

const { data: about, error, loading } = useFetch<About>(api.about)

function onImgError(e: Event) {
  const el = e.target as HTMLImageElement
  el.style.display = 'none'
}
</script>

<template>
  <div class="page-header">
    <p class="eyebrow">Get to know me</p>
    <h1>About Me</h1>
    <p>A little background on who I am and what I do.</p>
  </div>

  <div v-if="loading" class="state">Loading…</div>
  <div v-else-if="error" class="state error">{{ error }}</div>
  <div v-else-if="about" class="about">
    <div class="photo card">
      <img :src="about.photoUrl" alt="Profile photo" @error="onImgError" />
      <div class="photo-fallback">Add your photo</div>
    </div>

    <div class="info">
      <p class="bio">{{ about.bio }}</p>
      <dl class="details">
        <div v-for="field in about.details" :key="field.label" class="detail">
          <dt>{{ field.label }}</dt>
          <dd>{{ field.value }}</dd>
        </div>
      </dl>
    </div>
  </div>
</template>

<style scoped>
.about {
  display: grid;
  grid-template-columns: 320px 1fr;
  gap: 2rem;
  align-items: start;
}

.photo {
  position: relative;
  aspect-ratio: 4 / 5;
  overflow: hidden;
  display: grid;
  place-items: center;
}

.photo img {
  position: relative;
  z-index: 1;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.photo-fallback {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  color: var(--text-muted);
  font-size: 0.95rem;
}

.bio {
  font-size: 1.1rem;
  margin: 0 0 1.5rem;
  color: var(--text);
}

.details {
  margin: 0;
  display: grid;
  gap: 0.75rem;
}

.detail {
  display: grid;
  grid-template-columns: 140px 1fr;
  gap: 1rem;
  padding-bottom: 0.75rem;
  border-bottom: 1px solid var(--border);
}

.detail dt {
  color: var(--text-muted);
  font-weight: 600;
}

.detail dd {
  margin: 0;
}

@media (max-width: 760px) {
  .about {
    grid-template-columns: 1fr;
  }

  .photo {
    max-width: 320px;
  }

  .detail {
    grid-template-columns: 120px 1fr;
  }
}
</style>
