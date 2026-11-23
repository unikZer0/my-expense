import { useI18n } from '../features/i18n/I18nProvider';
import { Icon } from './Icon';
import { cents, money, formatDate, type Expense } from '../features/dashboard/useDashboardModel';
interface ExpenseCardsProps {
    expenses: Expense[];
    onEdit: (expense: Expense) => void;
    onDelete: (expense: Expense) => void;
}
export function ExpenseCards({ expenses, onEdit, onDelete }: ExpenseCardsProps) {
    const { tr, money, formatDate, categoryLabel, expenseDescription } = useI18n();
    return <div className="mobile-expense-list">{expenses.map(expense => <article className="mobile-expense-card" key={expense.id}>
    <div className="mobile-expense-summary"><span className="mobile-expense-symbol"><Icon name={expense.category === 'Food' ? 'coffee' : expense.category === 'Transport' ? 'ride' : 'wallet'} size={21}/></span><div><a href={`/expenses/${expense.id}`}>{expenseDescription(expense)}</a><span>{categoryLabel(expense.category)}</span></div><strong>{money(cents(expense.amount))}</strong></div>
    <div className="mobile-expense-meta"><time dateTime={expense.date}>{formatDate(expense.date)}</time><div><button onClick={() => onEdit(expense)} aria-label={tr("Edit {0}", { "0": expenseDescription(expense) })}>{tr("Edit")}</button><button onClick={() => onDelete(expense)} aria-label={tr("Delete {0}", { "0": expenseDescription(expense) })}>{tr("Delete")}</button></div></div>
  </article>)}</div>;
}
