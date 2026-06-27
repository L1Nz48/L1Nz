<script setup lang="ts">
import { api } from '@/services/api'
import { useFetch } from '@/composables/useFetch'
import type { Certificate } from '@/types'

const { data: certificates, error, loading } = useFetch<Certificate[]>(api.certificates)

function onImgError(e: Event) {
  const el = e.target as HTMLImageElement
  el.style.visibility = 'hidden'
}
</script>

<template>
  <div class="page-header">
    <p class="eyebrow">Credentials</p>
    <h1>Certificates</h1>
    <p>Certifications and courses I've completed.</p>
  </div>

  <div v-if="loading" class="state">Loading…</div>
  <div v-else-if="error" class="state error">{{ error }}</div>
  <div v-else-if="certificates" class="grid grid-3">
    <article v-for="cert in certificates" :key="cert.title" class="card cert">
      <div class="thumb">
        <img :src="cert.imageUrl" :alt="cert.title" @error="onImgError" />
      </div>
      <div class="body">
        <h3>{{ cert.title }}</h3>
        <p class="issuer">{{ cert.issuer }}</p>
        <div class="meta">
          <span class="date">{{ cert.date }}</span>
          <a
            v-if="cert.url"
            class="view"
            :href="cert.url"
            target="_blank"
            rel="noopener"
          >
            View credential →
          </a>
        </div>
      </div>
    </article>
  </div>
</template>

<style scoped>
.cert {
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.thumb {
  aspect-ratio: 4 / 3;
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
}

.body h3 {
  margin: 0 0 0.3rem;
  font-size: 1.1rem;
}

.issuer {
  color: var(--text-muted);
  margin: 0 0 1rem;
  font-size: 0.95rem;
}

.meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.date {
  font-size: 0.85rem;
  color: var(--text-muted);
}

.view {
  font-size: 0.9rem;
  font-weight: 600;
  color: var(--accent);
}
</style>
