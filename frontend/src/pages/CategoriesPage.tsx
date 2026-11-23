import { useI18n } from '../features/i18n/I18nProvider';
import { PageHeading } from '../components/PageHeading';
import { Icon } from '../components/Icon';
import { Modal } from '../components/Modal';
import type { WorkspaceModel } from '../features/workspace/useWorkspaceModel';
import type { ComponentProps } from 'react';
const categoryIcons: Record<string, ComponentProps<typeof Icon>['name']> = { tag: 'tag', coffee: 'coffee', utensils: 'coffee', wallet: 'wallet', ride: 'ride', car: 'ride', 'shopping-bag': 'wallet', receipt: 'wallet', calendar: 'calendar', chart: 'chart' };
const iconLabels: Record<string, string> = { tag: 'Tag', coffee: 'Coffee', wallet: 'Wallet', ride: 'Transport', calendar: 'Calendar', chart: 'Chart' };
interface CategoriesPageProps { model: WorkspaceModel; }
export function CategoriesPage({ model: m }: CategoriesPageProps) {
  const { tr, categoryLabel } = useI18n();
  const c = m.categoryModel;
  return <div className="dashboard-content workspace-page">
    <PageHeading title={tr('A place for everything')} description={tr('Give your spending a little structure with categories and subcategories.')} notice={m.auth.user ? tr('Categories are saved to your account.') : undefined} action={<button className="primary-button" disabled={c.loading || !!c.loadError || c.busy} onClick={m.newCategory}><Icon name="plus" size={17}/>{tr('New category')}</button>}/>
    <p className="info-strip">{tr('Default categories are read-only. Create your own categories for a more personal picture.')}</p>
    {c.loading && <p role="status">{tr('Loading categories…')}</p>}
    {c.loadError && <section className="dashboard-card form-card"><p role="alert">{tr(c.loadError)}</p><button className="secondary-button" onClick={c.reload}>{tr('Try again')}</button></section>}
    {!c.loading && !c.loadError && <section className="dashboard-card expenses-card categories-table-card">
      <div className="table-scroll" role="region" aria-label={tr('Categories')} tabIndex={0}>
        <table className="categories-table">
          <caption className="sr-only">{tr('Categories')}</caption>
          <thead><tr><th scope="col">{tr('Name')}</th><th scope="col">{tr('Parent category')}</th><th scope="col">{tr('Type')}</th><th scope="col">{tr('Subcategories')}</th><th scope="col" className="category-actions-heading">{tr('Actions')}</th></tr></thead>
          <tbody>{c.rows.map(({category, depth, ancestors}) => <tr key={category.id}>
            <th scope="row"><div className="category-table-name" style={{ paddingInlineStart: Math.min(depth, 4) * 16 }}>
              {depth > 0 && <span className="category-branch" aria-hidden="true">↳</span>}
              <span className="category-symbol" style={{ color: category.color, background: `${category.color}20` }}><Icon name={categoryIcons[category.icon] ?? 'tag'} size={18}/></span>
              <span>{categoryLabel(category.name)}</span>
            </div></th>
            <td className="category-ancestry">{depth ? ancestors.map(categoryLabel).join(' / ') : tr('Main category')}</td>
            <td><span className="subtle-badge">{category.system ? tr('Default') : tr('Custom')}</span></td>
            <td>{m.categoryRecords.filter(child => child.parentId === category.id).length}</td>
            <td><div className="row-actions"><button disabled={c.busy} onClick={() => c.newCategory(category.id)} aria-label={tr('Add subcategory to {0}', {0: categoryLabel(category.name)})}>{tr('Add subcategory')}</button>{!category.system && <><button disabled={c.busy} onClick={() => c.edit(category)} aria-label={tr('Edit {0}', {0: category.name})}>{tr('Edit')}</button><button disabled={c.busy} onClick={() => m.removeCategory(category)} aria-label={tr('Delete {0}', {0: category.name})}>{tr('Delete')}</button></>}</div></td>
          </tr>)}</tbody>
        </table>
      </div>
      {!c.rows.length && <p className="empty-expenses">{tr('No categories yet. Create your first category.')}</p>}
    </section>}
    {m.categoryDraft && <Modal title={m.categoryDraft.id ? tr('Edit category') : tr('New category')} onClose={() => { if (!c.busy) m.setCategoryDraft(null); }}><form onSubmit={m.saveCategory} className="workspace-form"><fieldset disabled={c.busy}>
      <label>{tr('Name')}<input autoFocus required maxLength={50} value={m.categoryDraft.name} onChange={e => m.setCategoryDraft({ ...m.categoryDraft!, name: e.target.value })}/></label>
      <label htmlFor="category-parent">{tr('Parent category')}</label><select id="category-parent" value={m.categoryDraft.parentId} onChange={e => m.setCategoryDraft({ ...m.categoryDraft!, parentId: e.target.value })}><option value="">{tr('None — main category')}</option>{c.parentOptions.map(category => <option key={category.id} value={category.id}>{categoryLabel(category.name)}</option>)}</select>
      <label>{tr('Icon')}<select value={m.categoryDraft.icon} onChange={e => m.setCategoryDraft({ ...m.categoryDraft!, icon: e.target.value })}>{[...new Set(['tag', 'coffee', 'wallet', 'ride', 'calendar', 'chart', m.categoryDraft.icon])].map(icon => <option key={icon} value={icon}>{tr(iconLabels[icon] ?? icon)}</option>)}</select></label>
      <label>{tr('Colour')}<input type="color" value={m.categoryDraft.color} onChange={e => m.setCategoryDraft({ ...m.categoryDraft!, color: e.target.value })}/></label>
      {c.error && <p role="alert" className="form-error">{tr(c.error)}</p>}<div className="modal-actions"><button className="secondary-button" type="button" onClick={() => m.setCategoryDraft(null)}>{tr('Cancel')}</button><button className="primary-button">{c.busy ? tr('Saving…') : tr('Save category')}</button></div>
    </fieldset></form></Modal>}
    {c.deleteTarget && <Modal title={tr('Delete category?')} onClose={() => { if (!c.busy) c.setDeleteTarget(null); }}><p>{tr('Delete “{0}”? Categories with linked expenses or subcategories must be reassigned first.', {0: c.deleteTarget.name})}</p>{c.error && <p className="form-error" role="alert">{tr(c.error)}</p>}<div className="modal-actions"><button disabled={c.busy} className="secondary-button" onClick={() => c.setDeleteTarget(null)}>{tr('Cancel')}</button><button disabled={c.busy} className="danger-button" onClick={m.confirmDeleteCategory}>{c.busy ? tr('Deleting…') : tr('Delete category')}</button></div></Modal>}
  </div>;
}
