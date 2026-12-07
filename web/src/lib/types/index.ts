export interface Transaction {
	id: number;
	mail_id: number;
	amount: number;
	balance: number;
	type: "add" | "subtract";
	description: string;
	completed: boolean;
	suspected_group_spend?: boolean;
	timestamp: string;
	currency: string;
	from: string;
	to: string;
	account: string;
	counterparty: string;
	tags?: Tag[];
	splits?: TransactionSplit[];
	mail?: Mail;
	bill_payment?: BillPayment;
}

export interface BillPayment {
	hash: string;
	bills: number;
	amount: number;
	users: string[];
	settled: boolean;
}

// Source mail of a transaction. body is empty for mails saved before bodies were kept.
export interface Mail {
	id: number;
	subject: string;
	from: string;
	to: string;
	date: string;
	body: string;
}

export interface User {
	id: number;
	name: string;
	email: string;
	whitelist: boolean;
	created_at: string;
}

export interface Tag {
	id: number;
	name: string;
	color?: string;
}

export interface TransactionSplit {
	id: number;
	transaction_id: number;
	user_id: number;
	amount: number;
	completed: boolean;
	reason?: string;
	user?: User;
	split_hash?: string;
	currency: string;
	created_at: Date;
}

export interface TelegramUser {
	id: number;
	chat_id: number;
	email: string;
	created_at: string;
}

export interface Statistics {
	totalSpent: number;
	totalReceived: number;
	balance: number;
	transactionCount: number;
	spendingByMonth: MonthlySpending[];
	spendingByTag: TagSpending[];
	pendingSplits: number;
	completedSplits: number;
}

export interface MonthlySpending {
	month: string;
	amount: number;
	count: number;
}

export interface TagSpending {
	tag: string;
	amount: number;
	count: number;
}

export interface ReminderRequest {
	split_ids: number[];
	angry?: boolean;
}

export interface ParseBillRequest {
	text: string;
	images: string[];
	transaction_id?: number;
}

export interface ParsedBill {
	description: string;
	total: number;
	shares: {
		user_id: number;
		name: string;
		amount: number;
		alias?: string;
		covers?: string[];
		reason?: string;
	}[];
	prorated?: boolean;
}

export interface BillSplitRequest {
	transaction_id: number;
	users: {
		user_id: number;
		amount: number;
		reason?: string;
	}[];
	aliases?: { alias: string; user_id: number }[];
}

export interface ApiResponse<T> {
	data?: T;
	error?: string;
	message?: string;
}

export interface UserSplitSummary {
	user: User;
	splits: TransactionSplit[];
	total_amount: number;
	bill_count: number;
}
