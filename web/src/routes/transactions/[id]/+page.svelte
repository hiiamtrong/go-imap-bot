<script lang="ts">
	import { onMount } from "svelte";
	import { page } from "$app/stores";
	import { api } from "$lib/api/client";
	import { listQuery } from "$lib/stores/transactions";
	import { formatCurrency, formatSignedCurrency, formatDate, formatAmount } from "$lib/utils/format";
	import type { Transaction } from "$lib/types";
	import BillSplitModal from "$lib/components/BillSplitModal.svelte";
	import TagSelector from "$lib/components/TagSelector.svelte";

	let transaction = $state<Transaction | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let showSplitModal = $state(false);
	let showTagSelector = $state(false);
	let isEditingDescription = $state(false);
	let editedDescription = $state("");
	let savingDescription = $state(false);

	const transactionId = $derived(parseInt($page.params.id || "0"));

	const MAIL_CSP = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src data:">`;
	let showMailSource = $state(false);
	const mailIsHtml = $derived(/<[a-z][\s\S]*>/i.test(transaction?.mail?.body ?? ""));

	onMount(async () => {
		await loadTransaction();
	});

	async function loadTransaction() {
		loading = true;
		error = null;

		const response = await api.getTransaction(transactionId);
		if (response.error) {
			error = response.error;
		} else if (response.data) {
			transaction = response.data;
		}

		loading = false;
	}

	async function handleCompleteSplit(splitId: number) {
		const response = await api.completeSplit(splitId);
		if (response.error) {
			alert("Error: " + response.error);
		} else {
			await loadTransaction();
		}
	}

	async function handleDeleteSplit(splitId: number) {
		if (!confirm("Are you sure you want to delete this split?")) return;

		const response = await api.deleteSplit(splitId);
		if (response.error) {
			alert("Error: " + response.error);
		} else {
			await loadTransaction();
		}
	}

	async function handleCompleteTransaction() {
		if (!transaction || transaction.completed) return;

		if (!confirm("Are you sure you want to mark this transaction as completed?")) return;

		const response = await api.completeTransaction(transactionId);
		if (response.error) {
			alert("Error: " + response.error);
		} else {
			await loadTransaction();
		}
	}

	function startEditingDescription() {
		if (transaction) {
			editedDescription = transaction.description;
			isEditingDescription = true;
		}
	}

	function cancelEditingDescription() {
		isEditingDescription = false;
		editedDescription = "";
	}

	async function saveDescription() {
		if (!transaction || !editedDescription.trim()) return;

		savingDescription = true;
		const response = await api.updateTransactionDescription(transactionId, editedDescription.trim());

		if (response.error) {
			alert("Error: " + response.error);
		} else if (response.data) {
			transaction = { ...transaction, ...response.data };
			isEditingDescription = false;
		}

		savingDescription = false;
	}

	function handleDescriptionKeydown(event: KeyboardEvent) {
		if (event.key === "Enter" && !event.shiftKey) {
			event.preventDefault();
			saveDescription();
		} else if (event.key === "Escape") {
			cancelEditingDescription();
		}
	}

	function getTransactionTypeColor(type: "add" | "subtract"): string {
		return type === "add" ? "text-green-600" : "text-red-600";
	}
</script>

<div class="space-y-6">
	<div class="flex items-center gap-3 sm:gap-4">
		<a
			href="/transactions{$listQuery}"
			class="text-gray-600 hover:text-gray-900 flex-shrink-0"
			aria-label="Back to transactions"
		>
			<svg class="w-5 h-5 sm:w-6 sm:h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
				<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
			</svg>
		</a>
		<h1 class="text-xl sm:text-2xl md:text-3xl font-bold text-gray-900">Transaction Details</h1>
	</div>

	{#if error}
		<div class="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-lg">
			{error}
		</div>
	{/if}

	{#if loading}
		<div class="card text-center py-12">
			<div
				class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"
			></div>
			<p class="mt-4 text-gray-600">Loading transaction...</p>
		</div>
	{:else if transaction}
		<!-- Transaction Info -->
		<div class="card">
			<div class="flex flex-col sm:flex-row sm:justify-between gap-4">
				<div class="flex-1 min-w-0">
					<div class="flex items-center gap-2 flex-wrap">
						{#if isEditingDescription}
							<input
								type="text"
								bind:value={editedDescription}
								onkeydown={handleDescriptionKeydown}
								onblur={saveDescription}
								disabled={savingDescription}
								class="text-lg sm:text-xl md:text-2xl font-bold text-gray-900 bg-white border border-primary-300 rounded px-2 py-1 focus:outline-none focus:ring-2 focus:ring-primary-500 w-full"
								autofocus
							/>
						{:else}
							<h2
								class="text-lg sm:text-xl md:text-2xl font-bold text-gray-900 break-words cursor-pointer hover:bg-gray-100 rounded px-1 -mx-1 transition-colors"
								ondblclick={startEditingDescription}
								title="Double-click to edit"
							>
								{transaction.description}
							</h2>
						{/if}
						{#if transaction.completed}
							<span
								class="inline-flex items-center px-2 sm:px-3 py-0.5 sm:py-1 bg-green-100 text-green-700 text-xs sm:text-sm font-medium rounded-full flex-shrink-0"
							>
								<svg
									class="w-3 h-3 sm:w-4 sm:h-4 mr-0.5 sm:mr-1"
									fill="none"
									stroke="currentColor"
									viewBox="0 0 24 24"
								>
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										stroke-width="2"
										d="M5 13l4 4L19 7"
									/>
								</svg>
								Completed
							</span>
						{/if}
					</div>
					<p class="text-sm sm:text-base text-gray-500 mt-2">{formatDate(transaction.timestamp)}</p>

					{#if transaction.tags && transaction.tags.length > 0}
						<div class="flex flex-wrap gap-1.5 sm:gap-2 mt-3 sm:mt-4">
							{#each transaction.tags as tag}
								<span
									class="px-2 sm:px-3 py-0.5 sm:py-1 bg-primary-100 text-primary-700 text-xs sm:text-sm rounded-full"
								>
									{tag.name}
								</span>
							{/each}
						</div>
					{/if}
				</div>
				<div class="sm:text-right flex-shrink-0">
					<p
						class="text-2xl sm:text-3xl md:text-4xl font-bold {getTransactionTypeColor(
							transaction.type
						)}"
					>
						{formatAmount(transaction.amount, transaction.type, transaction.currency || "VND")}
					</p>
					<p class="text-sm sm:text-base text-gray-500 mt-1 sm:mt-2">
						Balance: {formatCurrency(transaction.balance, transaction.currency || "VND")}
					</p>
				</div>
			</div>

			<div class="flex flex-col sm:flex-row gap-2 sm:gap-3 mt-4 sm:mt-6">
				<button
					onclick={() => (showSplitModal = true)}
					class="btn btn-primary text-sm sm:text-base"
				>
					<svg
						class="w-4 h-4 sm:w-5 sm:h-5 inline-block mr-1.5 sm:mr-2"
						fill="none"
						stroke="currentColor"
						viewBox="0 0 24 24"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z"
						/>
					</svg>
					Split Bill
				</button>
				<button
					onclick={() => (showTagSelector = true)}
					class="btn btn-secondary text-sm sm:text-base"
				>
					<svg
						class="w-4 h-4 sm:w-5 sm:h-5 inline-block mr-1.5 sm:mr-2"
						fill="none"
						stroke="currentColor"
						viewBox="0 0 24 24"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A1.994 1.994 0 013 12V7a4 4 0 014-4z"
						/>
					</svg>
					Add Tag
				</button>
				{#if !transaction.completed}
					<button
						onclick={handleCompleteTransaction}
						class="btn bg-green-600 hover:bg-green-700 text-white text-sm sm:text-base"
					>
						<svg
							class="w-4 h-4 sm:w-5 sm:h-5 inline-block mr-1.5 sm:mr-2"
							fill="none"
							stroke="currentColor"
							viewBox="0 0 24 24"
						>
							<path
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-width="2"
								d="M5 13l4 4L19 7"
							/>
						</svg>
						Mark as Completed
					</button>
				{/if}
			</div>
		</div>

		{#if transaction.bill_payment}
			<div class="card">
				<h3 class="text-lg sm:text-xl font-bold text-gray-900 mb-3 sm:mb-4">Bill payment</h3>
				<dl class="grid grid-cols-1 sm:grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm sm:text-base">
					<dt class="text-gray-500">Paid for</dt>
					<dd class="text-gray-900 break-words">
						{transaction.bill_payment.users.join(", ") || "-"}
					</dd>
					<dt class="text-gray-500">Bills</dt>
					<dd class="text-gray-900">{transaction.bill_payment.bills}</dd>
					<dt class="text-gray-500">Bills total</dt>
					<dd class="text-gray-900">
						{formatCurrency(transaction.bill_payment.amount, transaction.currency || "VND")}
					</dd>
					<dt class="text-gray-500">Cleared</dt>
					<dd class="text-gray-900">{transaction.bill_payment.settled ? "all bills" : "still open"}</dd>
					<dt class="text-gray-500">Memo hash</dt>
					<dd class="text-gray-900 break-all font-mono text-xs sm:text-sm">
						{transaction.bill_payment.hash}
					</dd>
				</dl>
			</div>
		{/if}

		<!-- Source mail -->
		<div class="card">
			<div class="flex items-center justify-between gap-3 mb-3 sm:mb-4">
				<h3 class="text-lg sm:text-xl font-bold text-gray-900">Source Mail</h3>
				{#if transaction.mail?.body && mailIsHtml}
					<button
						onclick={() => (showMailSource = !showMailSource)}
						class="text-primary-600 hover:text-primary-700 text-sm font-medium"
					>
						{showMailSource ? "Show rendered" : "Show source"}
					</button>
				{/if}
			</div>
			<dl class="grid grid-cols-1 sm:grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm sm:text-base">
				<dt class="text-gray-500">Notified by</dt>
				<dd class="text-gray-900 break-all">{transaction.from || "-"}</dd>
				{#if transaction.account}
					<dt class="text-gray-500">Account</dt>
					<dd class="text-gray-900 break-all">{transaction.account}</dd>
				{/if}
				{#if transaction.counterparty}
					<dt class="text-gray-500">Counterparty</dt>
					<dd class="text-gray-900 break-words">{transaction.counterparty}</dd>
				{/if}
				{#if transaction.mail}
					<dt class="text-gray-500">Subject</dt>
					<dd class="text-gray-900 break-words">{transaction.mail.subject || "-"}</dd>
					<dt class="text-gray-500">Received</dt>
					<dd class="text-gray-900">{formatDate(transaction.mail.date)}</dd>
				{/if}
			</dl>
			{#if !transaction.mail?.body}
				<p class="text-sm text-gray-500 mt-3">
					Mail body was not stored for this transaction (only mails received after body storage was
					added are kept).
				</p>
			{:else if mailIsHtml && !showMailSource}
				<iframe
					title="Mail body"
					sandbox=""
					srcdoc={MAIL_CSP + transaction.mail.body}
					class="w-full h-96 mt-3 border border-gray-200 rounded-lg bg-white"
				></iframe>
			{:else}
				<pre
					class="mt-3 p-3 max-h-96 overflow-auto whitespace-pre-wrap break-words text-xs sm:text-sm bg-gray-50 border border-gray-200 rounded-lg">{transaction.mail.body}</pre>
			{/if}
		</div>

		<!-- Bill Splits -->
		{#if transaction.splits && transaction.splits.length > 0}
			<div class="card">
				<h3 class="text-lg sm:text-xl font-bold text-gray-900 mb-3 sm:mb-4">Bill Splits</h3>
				<div class="space-y-3">
					{#each transaction.splits as split}
						<div
							class="flex flex-col sm:flex-row sm:justify-between sm:items-center gap-3 p-3 sm:p-4 bg-gray-50 rounded-lg"
						>
							<div class="flex-1 min-w-0">
								<p class="font-medium text-gray-900 text-sm sm:text-base truncate">
									{split.user?.name || "Unknown User"}
								</p>
								<p class="text-xs sm:text-sm text-gray-500 truncate">{split.user?.email}</p>
								{#if split.reason}
									<p class="text-xs sm:text-sm text-gray-600 mt-1 break-words">{split.reason}</p>
								{/if}
							</div>
							<div class="flex items-center justify-between sm:justify-end gap-3 sm:gap-4">
								<div class="sm:text-right">
									<p class="text-base sm:text-lg font-bold text-gray-900">
										{formatSignedCurrency(split.amount, split.currency || "VND")}
									</p>
									{#if split.completed}
										<span
											class="inline-flex items-center px-2 py-0.5 sm:py-1 bg-green-100 text-green-700 text-xs rounded-full mt-0.5 sm:mt-1"
										>
											<svg
												class="w-3 h-3 sm:w-4 sm:h-4 mr-0.5 sm:mr-1"
												fill="none"
												stroke="currentColor"
												viewBox="0 0 24 24"
											>
												<path
													stroke-linecap="round"
													stroke-linejoin="round"
													stroke-width="2"
													d="M5 13l4 4L19 7"
												/>
											</svg>
											Paid
										</span>
									{:else}
										<button
											onclick={() => handleCompleteSplit(split.id)}
											class="text-xs sm:text-sm text-primary-600 hover:text-primary-700 mt-0.5 sm:mt-1 whitespace-nowrap"
										>
											Mark as Paid
										</button>
									{/if}
								</div>
								{#if !split.completed}
									<button
										onclick={() => handleDeleteSplit(split.id)}
										class="text-red-600 hover:text-red-700 flex-shrink-0"
										aria-label="Delete split"
									>
										<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
											<path
												stroke-linecap="round"
												stroke-linejoin="round"
												stroke-width="2"
												d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
											/>
										</svg>
									</button>
								{/if}
							</div>
						</div>
					{/each}
				</div>

				<div class="mt-3 sm:mt-4 pt-3 sm:pt-4 border-t border-gray-200">
					<div class="flex justify-between text-base sm:text-lg font-bold">
						<span>Total Split:</span>
						<span>
							{formatSignedCurrency(transaction.splits.reduce((sum, split) => sum + split.amount, 0), transaction.currency || "VND")}
						</span>
					</div>
					<div class="flex justify-between text-xs sm:text-sm text-gray-600 mt-1 sm:mt-2">
						<span>Pending:</span>
						<span class="text-orange-600">
							{transaction.splits.filter((s) => !s.completed).length} people
						</span>
					</div>
				</div>
			</div>
		{/if}
	{/if}
</div>

{#if showSplitModal && transaction}
	<BillSplitModal
		{transaction}
		onClose={() => {
			showSplitModal = false;
			loadTransaction();
		}}
	/>
{/if}

{#if showTagSelector && transaction}
	<TagSelector
		{transaction}
		onClose={() => {
			showTagSelector = false;
			loadTransaction();
		}}
	/>
{/if}
