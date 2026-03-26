import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '@/api/client'

export interface CourseListItem {
  id: number
  display_name: string
  org: string
  course_id: string
  stats?: Record<string, number>
}

export const useCoursesStore = defineStore('courses', () => {
  const list = ref<CourseListItem[]>([])
  const current = ref<Record<string, unknown> | null>(null)
  const loading = ref(false)

  async function fetchList() {
    loading.value = true
    try {
      const { data } = await api.get('/courses')
      list.value = data.courses ?? []
    } finally {
      loading.value = false
    }
  }

  async function fetchOne(id: number) {
    loading.value = true
    try {
      const { data } = await api.get(`/courses/${id}`)
      current.value = data
      return data
    } finally {
      loading.value = false
    }
  }

  async function upload(file: File) {
    const fd = new FormData()
    fd.append('file', file)
    // Do not set Content-Type manually — browser/axios must add multipart boundary.
    const { data } = await api.post('/courses/upload', fd, {
      timeout: 600_000, // large OLX zips can take a while
    })
    return data
  }

  async function remove(id: number) {
    await api.delete(`/courses/${id}`)
    list.value = list.value.filter((c) => c.id !== id)
  }

  return { list, current, loading, fetchList, fetchOne, upload, remove }
})
