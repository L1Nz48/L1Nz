<script setup lang="ts">
import { api } from '@/services/api'
import { useFetch } from '@/composables/useFetch'
import type { SkillGroup } from '@/types'

const { data: groups, error, loading } = useFetch<SkillGroup[]>(api.skills)
</script>

<template>
  <div class="page-header">
    <p class="eyebrow">What I can do</p>
    <h1>Skills</h1>
    <p>Technologies and tools I work with, grouped by area.</p>
  </div>

  <div v-if="loading" class="state">Loading…</div>
  <div v-else-if="error" class="state error">{{ error }}</div>
  <div v-else-if="groups" class="grid grid-3">
    <div v-for="group in groups" :key="group.category" class="card group">
      <h3>{{ group.category }}</h3>
      <ul class="skills">
        <li v-for="skill in group.skills" :key="skill.name">
          <div class="row">
            <span>{{ skill.name }}</span>
            <span class="pct">{{ skill.level }}%</span>
          </div>
          <div class="bar">
            <div class="fill" :style="{ width: skill.level + '%' }"></div>
          </div>
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
.group {
  padding: 1.5rem;
}

.group h3 {
  margin: 0 0 1.25rem;
  font-size: 1.15rem;
}

.skills {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 1rem;
}

.row {
  display: flex;
  justify-content: space-between;
  margin-bottom: 0.4rem;
  font-size: 0.95rem;
}

.pct {
  color: var(--text-muted);
}

.bar {
  height: 8px;
  border-radius: 999px;
  background: var(--bg-elevated);
  overflow: hidden;
}

.fill {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, var(--primary), var(--accent));
}
</style>
