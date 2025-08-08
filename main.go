package main

import (
	"cli/notetaker/sqlc"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	_ "github.com/glebarez/go-sqlite"
	"github.com/urfave/cli/v3"
)



func main(){
	db, err := sql.Open(`sqlite`, `./notetaker.sqlite3`);
	if err != nil {
		log.Fatal(`Database connection failed.`, err.Error());
	}

	qs:= sqlc.New(db);

	var updateID = -1;
	var updateBody = ``;
	var updateCategory = ``;
	var updateTitle = ``;

	var addBody = ``;
	var addCategory = ``;
	var addTitle = ``;

	var removeCategory = []string{};
	var removeID = []int{};

	var selectID = []int{};
	var selectCategory = []string{};

	cmd := &cli.Command{
		Name: `noteTaker`,
		Version: `1.0`,
		Usage: `Take notes.`,
		UsageText: `Add, delete, modify and read notes.`,
		Description: `A note taker cli.`,

		Commands: []*cli.Command{
			&cli.Command{
				Name: `update`,
				Aliases: []string{`u`},
				Usage: `Update a field of a note.`,
				UsageText: `Update the title and/or the category and/or the body of a note.`,

				Flags: []cli.Flag{
					&cli.IntFlag{
						Name: `identifier`,
						OnlyOnce: true,
						Aliases: []string{`i`},
						Usage: `The id of the note to update.`,
						Value: -1,
						DefaultText: `-1`,
						Destination: &updateID,
					},
					&cli.StringFlag{
						Name: `body`,
						Aliases: []string{`b`},
						Usage: `The new body of the note`,
						Destination: &updateBody,
						DefaultText: `Empty string`,
						Value: ``,
					},
					&cli.StringFlag{

						Name: `title`,
						Aliases: []string{`t`},
						Usage: `The new title of the note`,
						Destination: &updateTitle,
						DefaultText: `Empty string`,
						Value: ``,
					},
					&cli.StringFlag{

						Name: `category`,
						Aliases: []string{`c`},
						Usage: `The new category of the note`,
						Destination: &updateCategory,
						DefaultText: `Empty string`,
						Value: ``,
					},
				},

				Action: func(ctx context.Context, c *cli.Command) error {

					if updateBody != ``{
						n, err := qs.UpdateNoteBody(ctx, sqlc.UpdateNoteBodyParams{
							ID: int64(updateID),
							Body: updateBody,
						})
						if err != nil {
							fmt.Println(`Could not update body of note of id:`, updateID);
						}else if n == 0{
							fmt.Println(`Could not find a note of id:`, updateID);
							return nil;
						}

						fmt.Println(`Updated body.`);
					}

					if updateTitle != ``{
						n, err := qs.UpdateNoteTitle(ctx, sqlc.UpdateNoteTitleParams{
							Title: updateTitle,
							ID: int64(updateID),
						})
						if err != nil {
							fmt.Println(`Could not update title of note of id:`, updateID);
						}else if n==0{
							fmt.Println(`Could not find note of id:`, updateID);
							return nil;
						}
						fmt.Println( `Updated title.`);
					}

					if c.IsSet(`category`){
						isValid := true;
						if updateCategory == ``{
							isValid = false;
						}
						n, err := qs.UpdateNoteCategory(ctx, sqlc.UpdateNoteCategoryParams{
							Category: sql.NullString{
								String: updateCategory,
								Valid: isValid,
							},
							ID: int64(updateID),
						})
						if err != nil {
							fmt.Println(`Could not update the category of note of id:`, updateID);
						}else if n == 0{
							fmt.Println(`Could not find a note of id:`, updateID);
							return nil;
						}
						fmt.Println( `Updated category.`)
					}

					return nil;
				},
			},
			&cli.Command{
				Name: `category`,
				Aliases: []string{`c`},
				Usage: `Get categories.`,
				UsageText: `Get all categories.`,

				Action: func(ctx context.Context, c *cli.Command) error {
					cats, err := qs.SelectNoteCategories(ctx);
					if err != nil {
						return cli.Exit(`Could not get categories` + err.Error(), 1);
					}

					if len(cats) == 0{
						fmt.Println(`No categories found.`);
						return nil;
					}

					for _, cat := range cats{
						fmt.Println(`CATEGORY NAME:`, cat.Category.String, `--- NOTE COUNT:`, cat.Count);
					}

					return nil;
				},
				
			},
			&cli.Command{
				Name: `get`,
				Usage: `Get notes.`,
				UsageText: `Get one or more notes.`,
				Aliases: []string{`g`},

				Flags: []cli.Flag{
					&cli.IntSliceFlag{
						Name: `id`,
						Aliases: []string{`i`},
						Usage: `Specify ID's to get notes.`,
						Value: []int{},
						DefaultText: `Empty int slice.`,
						Destination: &selectID,
					},
					&cli.StringSliceFlag{
						Name: `category`,
						Aliases: []string{`c`},
						Usage: `Get notes of categories given.`,
						Value: []string{},
						DefaultText: `Empty slice of strings.`,
						Destination: &selectCategory,
					},
				},

				Action: func(ctx context.Context, c *cli.Command) error {
					if len(selectID) != 0{
						for _, id := range selectID{

							note, err :=qs.SelectNote(ctx, int64(id));
							if err != nil {
								if errors.Is(err, sql.ErrNoRows){
									fmt.Println(`Could not find note with id:`, id);
									continue;
								}
								fmt.Println(`Something went wrong getting note with id:`, id, `Error:`, err.Error());
								continue;
							}
							
							fmt.Println(`NOTE ID:`, note.ID);
							fmt.Println(`CREATE AT:`, note.CreatedAt);
							fmt.Println(`CATEGORY:`, note.Category.String);
							fmt.Println(`NOTE TITLE:`);
							fmt.Println(note.Title);	
							fmt.Println(`NOTE BODY:`);
							fmt.Println(note.Body);
							fmt.Println(`------------------------`)
							
						}
						return nil;
					}

					if len(selectCategory) != 0{
						for _, cat := range selectCategory{
							if cat == ``{
								fmt.Println(`Category can not be empty.`);
								continue
							}
							notes, err := qs.SelectNotesWithCategory(ctx, sql.NullString{
								String: cat,
								Valid: true,
							})
							if err != nil {
								if errors.Is(err, sql.ErrNoRows){
									fmt.Println(`No results for:`, cat);
									continue;
								}
								fmt.Println(`Could not get notes of category:`, cat, `Error:`, err.Error());
								continue
							}

							if len(notes) == 0{
								fmt.Println(`No results for:`, cat);
								continue;
							}

							for _, note:= range notes{
								fmt.Println(`RESULTS FOR:`, cat)
								fmt.Println(`------------------------`)
								fmt.Println(`NOTE ID:`, note.ID);
								fmt.Println(`NOTE TITLE:`, note.Title);
								fmt.Println(`------------------------`)
							}
						}
						return nil;
					}

					notes, err := qs.SelectNotes(ctx);
					if err != nil {
						if errors.Is(err, sql.ErrNoRows){
							fmt.Println(`No results.`);
							return nil;
						}
						return cli.Exit(`Could not get notes.`, 1);
					}

					if len(notes) == 0{
						fmt.Println(`No result.`);
						return nil;
					}
					
					for _, note:= range notes{
						fmt.Println(`ID:`, note.ID);
						fmt.Println(`TITLE:`, note.Title);
						fmt.Println(`CATEGORY:`, note.Category.String);
						fmt.Println(`---------------------------`)
					}

					return nil;
				},
			},
			&cli.Command{
				Name: `add`,
				Usage: `Add a note`,
				Aliases: []string{`a`},
				UsageText: `Add a note by specifying title, category and body.`,

				Flags: []cli.Flag{
					&cli.StringFlag{
						Name: `category`,
						OnlyOnce: true,
						Aliases: []string{`c`},
						Usage: `Specify category.`,
						Value: ``,
						DefaultText: `Empty string.`,
						Destination: &addCategory,
					},
					&cli.StringFlag{
						Name: `title`,
						OnlyOnce: true,
						Required: true,
						Aliases: []string{`t`},
						Usage: `Specify title.`,
						Value: ``,
						DefaultText: `Empty string.`,
						Destination: &addTitle,
					},
					&cli.StringFlag{
						Name: `body`,
						OnlyOnce: true,
						Required: true,
						Aliases: []string{`b`},
						Usage: `Add the body of the note.`,
						Value: ``,
						DefaultText: `Empty string.`,
						Destination: &addBody,
					},
				},

				Action: func(ctx context.Context, c *cli.Command) error {
					if addBody == `` || addTitle == ``{
						return cli.Exit(`Note body and Title can not be empty.`, 1);
					}

					isValid := true;
					if addCategory == ``{
						isValid = false;
					}

					n, err := qs.InsertNote(ctx, sqlc.InsertNoteParams{
						Body: addBody,
						Title: addTitle,
						Category: sql.NullString{
							String: addCategory,
							Valid: isValid,
						},
					})

					if err != nil {
						return cli.Exit(`Could not insert note ` + err.Error(), 1);
					}

					fmt.Println(`Inserted`, n, `notes.`);

					return nil;
				},

			},
			&cli.Command{
				Name: `remove`,
				Aliases: []string{`rm`},
				Usage: `Remove a note`,
				UsageText: `Remove a note by specifying its id or remove all notes belonging to a category.`,

				Flags: []cli.Flag{
					&cli.StringSliceFlag{
						Name: `category`,
						Aliases: []string{`c`},
						Usage: `Remove all notes of the categories given.`,
						Value:  []string{},
						DefaultText: `Empty slice of strings.`,
						Destination: &removeCategory,
					},

					&cli.IntSliceFlag{
						Name: `identifier`,
						Aliases: []string{`i`},
						Usage: `Specify the id's of the notes to remove.`,
						Value: []int{},
						DefaultText: `Empty slice of integers.`,
						Destination: &removeID,
					},
				},

				Action: func(ctx context.Context, c *cli.Command) error {
					if len(removeID) != 0{
						var count = 0;
						for _, id := range removeID{

							n, err := qs.DeleteNote(ctx, int64(id));
							if err != nil {
								fmt.Println(`Could not delete note of id:`, id, `Error:`, err.Error());
								continue;
							}
							if n == 0{
								fmt.Println(`No notes of id:`, id);
								continue
							}

							count+=1;
						}

						fmt.Println(`Delete note count:`, count);
						return nil;
					}

					if len(removeCategory) != 0{
						for _, cat := range removeCategory{
							
							if cat == ``{
								n, err := qs.DeleteNullCategoryNotes(ctx);
								if err != nil {
									fmt.Println(`Could not delete notes without categories.`, err.Error());
									continue;
								}
								if n == 0{
									fmt.Println(`No notes without a category.`);
									continue;
								}

								fmt.Println(`Number of deleted notes without a category:`, n);
								continue;
							};

							n, err := qs.DeleteCategoryNotes(ctx, sql.NullString{
								String: cat,
								Valid: true,
							});

							if err != nil {
								fmt.Println(`Could not delete notes of category:`, cat, `Error:`, err.Error());
								continue;
							}
							if n == 0{
								fmt.Println(`No notes of category:`, cat);
								continue;
							}

							fmt.Println(`Deleted noted of`, removeCategory, `. Number of notes deleted:`, n);
						}
						return nil;
					}

					return cli.Exit(`Must give category or note id to remove notes.`, 1);
				},
			},
		},
	}

	err = cmd.Run(context.Background(), os.Args);

	if err != nil {
		fmt.Println(`Can not run cli.`, err.Error());
		os.Exit(1);
	}
}