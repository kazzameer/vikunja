import {computed} from 'vue'
import {useInfiniteQuery} from '@tanstack/vue-query'
import {bucketHistoryQuery} from '@/client/queries/taskBucketHistory'

export function useTaskBucketHistory(taskId: () => number, expanded: () => boolean) {
	const query = useInfiniteQuery(computed(() => ({
		...bucketHistoryQuery(taskId()),
		enabled: taskId() > 0 && expanded(),
	})))
	const events = computed(() => {
		const rows = query.data.value?.pages.flatMap(page => page.items) ?? []
		return [...new Map(rows.map(row => [row.id, row])).values()]
	})
	return {...query, events}
}
