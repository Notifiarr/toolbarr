<script lang="ts">
  import { Container, Row } from '@sveltestrap/sveltestrap'
  import BGLogo from '/src/libs/BackgroundLogo.svelte'
  import { _ } from '/src/libs/Translate.svelte'
  import { Card } from '@sveltestrap/sveltestrap'
  let { hidden = $bindable(false) } = $props()
</script>

<BGLogo {hidden} url="notifiarr">
  <Container fluid>
    <Row>
      <h1>{$_('OtherTools')}</h1>
      <Card body color="danger">{$_('incompletePage')}</Card>
      <p>
        No idea what goes here. <open-browser
          href="https://github.com/Notifiarr/toolbarr/issues/new">
          Gimme ideas!
        </open-browser>
      </p>
    </Row>
  </Container>
</BGLogo>
