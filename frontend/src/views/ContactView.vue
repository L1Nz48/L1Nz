<script setup lang="ts">
import { api } from '@/services/api'
import { useFetch } from '@/composables/useFetch'
import type { Contact } from '@/types'

const { data: contact, error, loading } = useFetch<Contact>(api.contact)
</script>

<template>
  <div class="page-header">
    <p class="eyebrow">Let's connect</p>
    <h1>Contact</h1>
    <p>Feel free to reach out — I'm always happy to chat.</p>
  </div>

  <div v-if="loading" class="state">Loading…</div>
  <div v-else-if="error" class="state error">{{ error }}</div>
  <div v-else-if="contact" class="contact">
    <div class="grid grid-3">
      <a class="card item" :href="`mailto:${contact.email}`">
        <span class="label">Email</span>
        <span class="value">{{ contact.email }}</span>
      </a>
      <a class="card item" :href="`tel:${contact.phone}`">
        <span class="label">Phone</span>
        <span class="value">{{ contact.phone }}</span>
      </a>
      <div class="card item">
        <span class="label">Location</span>
        <span class="value">{{ contact.location }}</span>
      </div>
    </div>

    <h3 class="socials-title">Find me online</h3>
    <div class="socials">
      <a
        v-for="social in contact.socials"
        :key="social.platform"
        class="card social"
        :href="social.url"
        target="_blank"
        rel="noopener"
      >
        <span class="platform">{{ social.platform }}</span>
        <span class="handle">{{ social.handle }}</span>
      </a>
    </div>
  </div>
</template>

<style scoped>
.item {
  padding: 1.5rem;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  transition: border-color 0.2s ease, transform 0.15s ease;
}

a.item:hover,
.social:hover {
  border-color: var(--primary-hover);
  transform: translateY(-2px);
}

.label {
  font-size: 0.8rem;
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: var(--accent);
}

.value {
  font-size: 1.05rem;
  word-break: break-word;
}

.socials-title {
  margin: 2.5rem 0 1rem;
  font-size: 1.15rem;
}

.socials {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
}

.social {
  padding: 1rem 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  min-width: 200px;
  transition: border-color 0.2s ease, transform 0.15s ease;
}

.platform {
  font-weight: 600;
}

.handle {
  color: var(--text-muted);
  font-size: 0.9rem;
}
</style>
