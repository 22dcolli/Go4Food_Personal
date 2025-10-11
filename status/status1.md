# Senior Design Project
## Status Update \#1
10 October 2025

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Rose
    
### Recap
<!-- What was planned the last 3 weeks? -->
The Go4Dev team has established both a group chat for quick communication and a server to manage assets, notes, and resources on Discord. Keifer set up a when2meet to gather each member's availability, and based on the group's feedback, we agreed to meet on Mondays around 1:30pm.

Our first meeting on 22 Sep. 2025 outlined what we needed to pitch to the class and steps after the pitch. It was also held to get members involved in meetings such that the time required to figure out consistent meetings didn't intersect with time required to finish other assignments (both in this class and others). Our initial goal after the meeting was to create a mock-up design and research web-hosting/scraping services.

This did not occur between meetings; we only created mock-up designs and flowcharts during our meetings. The September 30th meeting saw on-paper design drafts (photos/mockup-1a and -1b) and whiteboard usage to differentiate stretch goals and deliverables.

The advisor meeting with Professor Ward offered logistic analysis (which can be found in the meeting notes **25-10-07.txt**). Using this analysis, group members decided to diagram how the app works and which components need to be implemented for which step the app takes. The results can be found in **photos/basic-flow-diagram-1a.jpg**.

The plan moving forward is to ensure each member completes their tasks from the Oct. 7th meeting and to research web-scraping methodologies, as this is a major component of the project. 

### Tasks Completed
<!-- Descriptions of tasks completed (and by whom) -->
- Keifer - Added initial repository structuring, AI attempt, template and completion of status MD
- Daniel - Organized and diagrammed ideas to split backend components into completable chunks
- Megan - Arranged advisor meeting, provided further stretch goal ideas, decided on tech stack
- Ishita - Sketched mock-up designs of frontend components
- Assel - Offered suggestions

### Successes
<!-- What were you group accomplishments?
Were there other things you tried that did not work and why? -->
We arranged a schedule to optimize the people available for group meetings, and each meeting had great turnout so far. These are the points in time where we get the most done given we, as senior CS undergrads, tend to be rather busy.

We have also set up a working repository structure to contain diagrams, future program code, and status updates. This will optimize time searching for files compared to combing through every file in the main repository directory.

As time went by, it became apparent that tasks were not fully completed if assigned to the general group. To mitigate this issue, we began deferring tasks to each group member so as to divide workload evenly. This ideally should both set expectations for everyone in the group and accelerate work completion to a noticeable velocity so each member can bounce ideas off of each update.

Finally, we agreed to begin coding around early November to get a jump start on the project. It should be worthy to note at least one of the group member's workloads is expected to increase dramatically next semester, so it would be nice to fit work in while there still exists wiggle room.

### Roadblocks/Challenges
<!-- Describe the challenges; did you overcome them or are still challenges left? Do you need help with it? -->
We noted that a big hurdle in development will be implementing the web-scraping: where will the sources come from? Do we need text recognition from images? Some websites ensure traffic is human; how do we work around this?

Another challenge we need to overcome is allocating time for this project. This class being 1 credit hour does not necessarily imply the workload will be light. The more group members can do and otherwise push to the repository during this semester, the less stress we have to face when unexpected events occur in the latter half of the course.

### Pitch Changes/Deviations
The Sept 22nd meeting also brought new ideas to the table. We considered most of them to be stretch goals, as we want to implement basic functionality into the application, but a major component brought up was the idea of relevance. More specifically, relevance changes based on how strong the user's opinions are for factors like allergens, cost, location, and served items, so one idea we had is that we add custom weights to these factors. This was solidified in the 10/07 meeting; the work will be completed in the "sorting" block in the basic flow diagram in /photos.

Also, to comply with legal matters, we will need to include an opt-out setting for companies that do not wish to have their resources web-scraped.

### Completion Confidence 
Scale of 1-5; 1 not-confident; 3 = toss-up; 5 = confident. \
Assel: *4* \
Keifer: *4* \
Daniel: *4* \
Ishita: *4* \
Megan: *4* \
Group Average: **4** (I'm serious)

### Group Dynamics 
<!-- Is your group working or are there problems?-->
All five members have actively contributed to the planning phase of the project. The project pitch document involved setup and drafting from Keifer, Assel, and Daniel. Ishita and Megan worked on revising the document prior to Daniel submitting the document.

In regards to meetings, at least four out of five people have showed up to each meeting, and each member seems to contribute towards the project by offering new ideas or building on/challenging others. 

We have finally set up a group chat for quick communication. Aside from Senior Design, the team does not share many classes together, so in-person discussion opportunities are severely limited.

### Project Uniqueness
<!-- Take some time and search.  What projects are similar or already doing what you project is doing?   How is your project different from projects that already exists?  (this may requirement changes from the Pitch document and an update to 5 above) -->
TripAdvisor hosts a "food near me" function (as found in https://www.tripadvisor.com/Restaurants), but this appears to be a subset of the functionality of the site as a whole. People who use this service may use it in conjunction with planning travels to other places as opposed to an immediate need for food.

Similarly, DoorDash provides food items, prices, and reviews, but the purpose of the app is to provide delivery service as opposed to simply providing information for in-person attendance.

What sets this project apart from others is that the application is designed exclusively for the purpose of finding *relevant* food and is therefore more finely tuned. On a typical maps app, each search presumably is independent from each other (aside from any displayed search history). This application's complexity will include optimal UI in turn require storage of preferences so that these results do not need to be completed (and risk monotony) upon each search result.

The implemented programming languages will also separate the application from its competitors, given the backend is in Go and the frontend in React. The team may be able to take advantage of Go's concurrent programming features to 


### Generative AI Utilization
<!-- Take some time and check out generative AI products, which there are many and varied products from code generation, UI creation/generation, image/audio/video/animation generation, story generation products.  They have all improved amazingly over the last 12 months.   Which generative AI products or LLMs can help you with your project and which parts?  Saying none, is not an acceptable answer.  Using AI to make your project better is not a bad thing. -->

Generating the first AI attempt for the project has led to the conclusion that AI seems more promising to generate valid assets and ideas.

If AI is to be implemented in the project, it should generate *templates* and ideas rather than *implementations*. Code can be extremely unintuitive to debug, but debugging user-created code can help save hours of time. Moreover, an image-generative AI model may know more about color theory and spacing to provide tips and schematics of an ideal UI design. It could also create short animations to make pieces of the application look much smoother. 

With the data generative AI trains off of, if web-scraping becomes too much of an issue, we could defer to AI to find the details of restaurants for the app, but this is considered to be a last resort with the (very high) hallucination rate.