<script setup lang="ts">
const year = new Date().getFullYear()
</script>

<template>
  <footer class="footer">
    <div class="container footer-inner">
      <p>&copy; {{ year }} Portfolio. Built with Vue &amp; Go.</p>
    </div>
  </footer>
</template>

<style scoped>
.footer {
  border-top: 1px solid var(--border);
  background: rgba(11, 16, 32, 0.6);
}

.footer-inner {
  padding: 1.5rem 1.25rem;
  text-align: center;
}

.footer p {
  margin: 0;
  color: var(--text-muted);
  font-size: 0.9rem;
}
</style>
