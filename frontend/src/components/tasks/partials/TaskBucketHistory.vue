<template>
	<details
		class="bucket-history"
		@toggle="expanded = ($event.target as HTMLDetailsElement).open"
	>
		<summary>{{ t('task.bucketHistory.title') }}</summary>
		<template v-if="expanded">
			<p
				v-if="isPending"
				role="status"
			>
				{{ t('misc.loading') }}
			</p>
			<div
				v-else-if="isError"
				role="alert"
			>
				{{ t('task.bucketHistory.error') }}
				<XButton
					variant="tertiary"
					@click="refetch()"
				>
					{{ t('sharing.retry') }}
				</XButton>
			</div>
			<p v-else-if="!events.length">
				{{ t('task.bucketHistory.empty') }}
			</p>
			<template v-else>
				<ol>
					<li
						v-for="entry in events"
						:key="entry.id"
					>
						<div>
							<span v-if="entry.from_bucket_id">{{ entry.from_title }}</span>
							<span v-if="entry.from_bucket_id && entry.to_bucket_id"> → </span>
							<span v-if="entry.to_bucket_id">{{ entry.to_title }}</span>
							<span class="reason">{{ t(`task.bucketHistory.reason.${entry.reason}`) }}</span>
						</div>
						<div class="metadata">
							<time :datetime="entry.created_at">{{ formatDate(entry.created_at, 'D MMM YYYY, HH:mm:ss') }}</time>
							· {{ entry.view_title }} · {{ entry.actor_name || t(`task.bucketHistory.actor.${entry.actor_type}`) }}
						</div>
					</li>
				</ol>
				<XButton
					v-if="hasNextPage"
					variant="tertiary"
					:loading="isFetchingNextPage"
					@click="fetchNextPage()"
				>
					{{ t('task.bucketHistory.more') }}
				</XButton>
			</template>
		</template>
	</details>
</template>

<script setup lang="ts">
import {ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {useTaskBucketHistory} from '@/composables/useTaskBucketHistory'
import {formatDate} from '@/helpers/time/formatDate'

const props = defineProps<{taskId: number}>()
const {t} = useI18n({useScope: 'global'})
const expanded = ref(false)
const {events, isPending, isError, refetch, hasNextPage, fetchNextPage, isFetchingNextPage} =
	useTaskBucketHistory(() => props.taskId, () => expanded.value)
</script>

<style scoped lang="scss">
.bucket-history {
	margin-block: 1.25rem;
	overflow-wrap: anywhere;

	summary {
		cursor: pointer;
		font-weight: 600;
		padding-block: .625rem;
	}

	ol {
		list-style: none;
		margin: 0;
	}

	li {
		border-inline-start: 2px solid var(--grey-300);
		padding: .5rem .875rem;
	}

	.metadata, .reason {
		color: var(--grey-600);
		font-size: .875rem;
	}

	.reason {
		margin-inline-start: .5rem;
	}
}
</style>
