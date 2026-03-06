# Senior Design Project
## Status Update \#5
27 February 2025

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Rose

## For each group member:
### Assel Alijazwe
<<<<<<< HEAD

### Daniel Collins

### Keifer Buss

1.) My plans included:
=======
1. **Tasks Completed**:
    - **Database & Planning**: Set up the MySQL database, exported the blueprint to GitHub for the team, and established project deadlines.
    - **Exhaustive Discovery**: Upgraded the Google Places search script to bypass the 60-result limit, successfully finding all 131 restaurants in Laramie.
    - **Pipeline Upgrades**: Improved the data extraction script with Smart Resume (to recover from crashes) and deep-crawling to specifically target menu pages.

2. **Current Blockers**:
    - **API Limits**: Hit credit limits with ScraperAPI. Relying on just one scraping tool is preventing us from processing all 131 restaurants at once.

3. **Future Steps**:
    - **Multi-API Setup**: Integrate additional scraping APIs to bypass credit limits and distribute the workload.
    - **Batch Processing**: Run all 131 restaurants through the newly upgraded pipeline to generate the master data file.
    - **Database Ingestion**: Write a script to automatically load the finalized restaurant data into the MySQL database.
    - **Image/PDF Menus**: Develop a strategy to extract menu data from restaurants that only use images or PDFs instead of text.

### Daniel Collins
1. Recap
    * The original plan for the last two weeks was to assist Assel in development of the data acquisition pipeline. Additionally it was planned to manage the group funding and purchase all the services and softwares that the group needed.
2. Tasks Completed
    * Helped create a contact email for the group.
        * As of now this is considered a success as the email is online and functioning.
            * HOWEVER, this is considered a top blocker during the past few weeks, because it took about 5 different attempts to create an account that was not flagged and disabled by google within the first few days. Additionally the account currently active was deactivated, which caused significant stress because at that point we believed it was working ok and had made purchases linked to that account. As of now the appeal was granted and there have been no further issues.
    * Additionally met our group advisor Jim Ward at the CEPS Business Office to meet with Shannon Kay Stevens who is our groups primary contact for purchasing and financial information.
        * The most important of the purchases were made so this can be considered a success.
            * Some of the services we budgeted for require the contact of a sales associate, which means we are actively waiting on responses from some. Additionally this ties back to the account issue, as for a time it was believed all purchases were lost.
    * Worked with Ms.Stevens to purchase the highest priority items from our created budget.
        * This is a success as after a few meetings the purchasing process has been practiced and reviewed to be correct.
    * Continued to sandbox a version of the data acquisition pipeline in efforts to get more accurate data in addition to setting a foundation for multiple APIs to be used in conjunction.
        * Limited Success as the APIs still do not work together smoothly.
    * Drafted a letter of thanks to the Bauer Organization for the funding.
    * Unrelated Blocker:
        * Within the past business week I was unable to complete as much work as I wanted because of a personal tragedy which required me to leave Laramie for a few days.
3. Plan for the next 2 Weeks
    * Hopefully make the final purchases.
    * Make a Microsoft Email as a backup to the google email.
    * Work with Assel to combine our 2 Pipelines to function together.

### Keifer Buss
1.) Recap of my plans:
>>>>>>> 06ed1d64b0102609860f1b706591f07381de14ec
- Implementing keyword regex
- Researching formatted data
- Subpattern extraction
- Completing scoring algorithm

2.) Tasks completed:

<<<<<<< HEAD
  A: Descriptions
  - Completed (rough) parallel mergesort in Go with the sync package (https://pkg.go.dev/sync) (~1 hour)
  - Found the go regex package documentation (https://pkg.go.dev/regexp) and learned some matching calls (~1 hour)
  - Prepared search implementation by stuffing functions with pseudocode (~1 hour)
  - Played with [regex101](https://regex101.com) to determine ssome allergen keywords ("no __") (~1 hour)

  B: Metrics:
  In total, I contributed around 7 hours of work spread across 2 weeks. Final line count of code/comments is ~120.

  C: The workload in conjunction to this is at its most extreme. In addition to the career fair and the 17 credit hours I'm taking this semester, I'm in the process of applying to an undergraduate research opportunity with several requirements (one of which is a 1000-1500 word statement). Once I finish applying, I expect to pick up my pace slightly.

3.) For the next two weeks, I plan to 

### Ishita Patel

### Megan Rose
=======
  A: Description:
  The work completed these two weeks focused on organization and implementation of the pseudocode. First, I started by organizing an idea of a food entry struct of a that the database could pull from. This also helped in developing prototypes of the functions outlined in the pseudocode. Afterwards, I began to work on the scoring algorithm for combined attributes and promptly realize this algorithm would be much more complicated than initially anticipated. This is because each category can be distributed differently and thus needs to have a different scoring algorithm. For example, the hours until a restaurant closes differs in distribution compared to that of calories. Also, time is bounded within a 24-hour or 7-day interval whereas calories do not have a general upper bound (although high-valued items may be infeasible for consumption). Since we desire to bound values from $0$ to $100$ per category, I ended up deciding to use a logistic model that is calculated from sample points. This has been implemented in pseudocode for real-valued traits. Finally, I delivered on my promise to work on the regular expressions (which started out.. not pretty). In addition to the initial regex to identify allergens, I have began working on regex for desired sorting metrics (e.g. "near me", "best", "closing soon"). The allergen regex has also been separated and implements capturing syntax so that obtaining said allergens/restrictions is trivial.

  B: Metrics:
  In total, I contributed around 7 hours of work spread across 2 weeks. Changed line count of code/comments is ~200.

  C: Blockers:
  During our meeting after class, we developed a database model to develop database consistency. Megan created and linked structs to the database, so she unintentionally cut the work to (extensively) research data formatting. My plans were once more not fulfilled to absolute completion given the high amount of workload in other classes and the unforeseen scope of the search algorithm. However, what was lost in implementation this week was made up in extensive planning for the next two-week tribulations. I am still happy with the work I have put in between this status update and the last.

3.) Further plans:
I plan on completing, refining, and testing my algorithms in scoring, weighting, and filtering algorithms in the next two weeks. We have also run into the issue of handling missing data, so I will also need to consider how to handle null values in the search algorithm. If time permits, I want to figure out the logistics of sorting entries versus reapplying filters. 

### Ishita Patel
1. Recap:
  - The main plan was to start working on some of the other UI pages.
2. Tasks Completed: 

    A) Within these two weeks, I was able to add the icons plus their label on the settings side bar using React Icons. I then went ahead with some additional CSS to the frontend, such as adding a placeholder in the search bar that says Ex. Cheapest Milkshake Near Me, which goes away when the user clicks on the search bar. I also added some drop shadows to the search bar, the hamburger icon, and the filter button to make it look like the components are more alive and less flat. I changed the submit button to a circle with an up arrow, which was also a React Icon. Then once Megan was able to implement the React Router, we were able to link to the profile page, where I then continued to work. I learned how checkboxes work to create our filters list and added them to the profile page. Then I tried to implement a gradient that would fill the whole screen, but I couldn't manage to do it using div's or changing the body color, and decided to create the gradient I wanted in Adobe Illustrator, then using the image as a wallpaper, similar to how the food wallpaper was implemented. Megan added the settings side bar into the components as we would be using it again on each UI page. This prompted a slight restructuring of the settings side bar as I realized, when we are in the profile, we don't need a profile icon, we want a way back to the food finder. So, I implemented a conditional logic moment where the icon and the link changes based on what UI page the user is currently on. Then I just tried to edit some of the CSS on the profile page to see what page structuring looked the best. At some point between the weeks, we realized our original gmail got disabled for suspicious activity, we created a new one that also within 20 minutes of creation got disabled for the same reason. I created another gmail account, that was fine for some time and Daniel bought subscriptions using that account, and has currently been verified, but may run into problems again.
    
    B) Working on the mentioned items, took around 7-8 hours approximately. Since the previous status update document, we have met as a group twice, and discussed a little more after the standup about purchasing some of our budgeted items.
    
    C) I don't think there was a specific task that didn't get completed since the goal was to work on other UI pages. There could have been more time spent on the profile page, which could have been slightly delayed by the react router setup, however, it did involve lots of moving pieces around so the time dedicated to it was very necessary. For the most part though, the biggest goal was to get the filter checkboxes added to the profile page and that was accomplished!
3. Next 2 Weeks:
- The goal is to keep working on the profile page and trying to get more of the user profile side worked on, like the sign in or create an account functionality to be able to save filter preferences. Also, to keep working on the styling and find out what looks like the best layout. 

### Megan Rose
1. Over the past two weeks, the following tasks were planned: reviewing pull requests, collaborating with Daniel on database planning, furthering the work on the backend logic of the application, and assisting where else was necessary.
2.

a. Over the past couple of weeks, I have completed tasks related to the code of the project and pull requests. First, I worked on getting page rendering to work so we could switch between different pages using routing. Due to this, I changed the structure of the frontend to have different folders such as pages and component folders. The component folder will allow for reuse of components we want for different pages. The pages folder will allow for more organization when editing, for example, the Profile page and Home page. Next, I worked on integrating the database. In our team meeting, we had gone over an idea of how we wanted the database to be structured while Keifer drew the ER Diagram during the discussion. Assel then made a schema and seed data that I was able to utilize in the integration of the database. I referenced Go documentation on this topic, which was helpful in the integration. Within this task, I also reorganized the backend for a more real-world application that would also help make changes later. Reorganization was with separating the routes, handlers, and db. Since the files are separated, changes that need to be made should be easier and smoother. After being able to implement the database, I worked on more endpoints. The endpoints I focused on related to the profile such as a POST, creating a new user, 2 GET requests to get one user and one for all users, PUT, to edit any changes, and a DELETE to remove users from the database. When testing these API calls, I then learned how to use Postman to easily test the endpoints. I also worked on reviewing pull requests and learning how to efficiently give feedback. 

b. Overall, I have spent about 18 hours working over the past couple of weeks. Our group met about 3 times over the period as well. 

c. I don't feel I had tasks that were planned that I did not complete.

3. Over the next couple of weeks, I hope to get a few more things done. I plan on working on how to give the information via query parameters to the backend. I also hope to figure out a way to have admin access related to the page.
>>>>>>> 06ed1d64b0102609860f1b706591f07381de14ec


### As a group:

<<<<<<< HEAD
1. 
2. Confidence Levels:

   Assel: /5

   Daniel: /5

   Keifer: /5

   Ishita: /5

   Megan: /5

   Average: /5
=======
1. We decided for accessibility and usage to change the filters, so that everyone can use them without creating a sign in within the profile section. We took this one step further by deciding to add the profile filters to the filter tab for ease of use and have decided to write a small message that informs the user if they want to save their filters, to head to the profile and create an account! No further deviations from the plan.
2. Confidence Levels:

   Assel: 4.5/5

   Daniel: 3.6/5

   Keifer: 4/5

   Ishita: 4.2/5

   Megan: 4.5/5

   Average: 4.16/5
>>>>>>> 06ed1d64b0102609860f1b706591f07381de14ec
