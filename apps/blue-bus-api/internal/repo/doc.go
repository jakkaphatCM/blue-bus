// Package repo is a thin wrapper over GORM.
//
// DB embeds *gorm.DB, so every GORM method is still available. Repository[T]
// adds generic, context-aware CRUD. Transactions travel in the context:
// any Repository call made with a context returned inside DB.InTx joins
// that transaction automatically.
//
// repo is driver-agnostic; pass any gorm.Dialector:
//
//	db, err := repo.Open(postgres.Open(dsn))
//	users := repo.New[User](db)
//
//	err = db.InTx(ctx, func(ctx context.Context) error {
//		if err := users.Create(ctx, &u); err != nil {
//			return err // rolls back
//		}
//		return orders.Create(ctx, &o)
//	})
//
// Installed by the banana CLI (you own this code; edit freely):
//
//	banana install repo/base
package repo
