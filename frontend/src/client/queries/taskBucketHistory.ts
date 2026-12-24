import {infiniteQueryOptions} from '@tanstack/vue-query'
import {taskBucketHistoryList} from '@/client/generated'
import {toPaginated} from './pagination'

export const bucketHistoryKeys = {
	all: ['taskBucketHistory'] as const,
	task: (taskId: number) => [...bucketHistoryKeys.all, taskId] as const,
}

export function bucketHistoryQuery(taskId: number) {
	return infiniteQueryOptions({
		queryKey: bucketHistoryKeys.task(taskId),
		initialPageParam: 1,
		gcTime: 0,
		staleTime: 0,
		meta: {handlesError: true},
		queryFn: async ({pageParam, signal}) => {
			const {data} = await taskBucketHistoryList({
				path: {task: taskId},
				query: {page: pageParam, per_page: 20},
				signal,
			})
			return toPaginated(data, pageParam)
		},
		getNextPageParam: last => last.page < last.total_pages ? last.page + 1 : undefined,
	})
}
